# Producción en Lightsail (COEN)

Runbook operativo de la instalación de Comledge en una sola instancia Lightsail
con PostgreSQL en disco adjunto, adjuntos en S3 y respaldos en S3. La topología y
el costo están en [`infra/README.md`](../../infra/README.md).

## 1. Requisitos previos

- Cuenta AWS **exclusiva de COEN** con tarjeta configurada en Billing.
- Credenciales AWS con permiso para crear Lightsail, S3, IAM y Budgets.
- `terraform >= 1.10`, `aws`, `pnpm`, `node`, `go` y un par de llaves Lightsail.
- El subdominio `comledge.coen.mx` se administra fuera de AWS; solo necesitas la
  IP estática que entrega Terraform.

Acceso SSH: crea el key pair en Lightsail antes del `apply` y pasa su nombre en
`key_pair_name`. La instancia no abre el puerto 22 por defecto
(`ssh_allowed_cidrs = []`); habilítalo temporalmente solo desde una IP conocida.

## 2. Backend de estado

```bash
cd infra/bootstrap
cp terraform.tfvars.example terraform.tfvars
# expected_aws_account_id y state_bucket_name con la cuenta COEN real
terraform init -backend=false
terraform plan -out=tfplan
terraform apply tfplan

cp backend.s3.tf.example backend.tf
terraform init -migrate-state \
  -backend-config="bucket=<state_bucket>" \
  -backend-config="key=bootstrap/terraform.tfstate" \
  -backend-config="region=us-east-1" \
  -backend-config="encrypt=true"
terraform state list
```

`use_lockfile = true` guarda el bloqueo como `<key>.tflock` en el mismo bucket
versionado. No uses `dynamodb_table`.

## 3. Infraestructura de producción

```bash
cd infra/lightsail
cp terraform.tfvars.example terraform.tfvars
# expected_aws_account_id, key_pair_name, availability_zone, alert_email
terraform init \
  -backend-config="bucket=<state_bucket>" \
  -backend-config="key=production/lightsail/terraform.tfstate" \
  -backend-config="region=us-east-1" \
  -backend-config="encrypt=true"
terraform fmt -check
terraform validate
terraform plan -out=tfplan
terraform apply tfplan
```

Revisa en el `plan` que el disco y los buckets tengan `prevent_destroy` y que
solo se abran 80/443. Toma nota de:

- `static_ip` → registro `A` de `comledge.coen.mx` fuera de AWS.
- `files_bucket` y `backups_bucket`.
- `runtime_iam_user`.
- `bootstrap_command`.

## 4. Preparar la instancia

El script de bootstrap es idempotente y no borra datos: si el disco ya tiene un
clúster, solo recarga configuración, roles y `systemd`.

El bootstrap toma `backup-postgres.sh` **del mismo directorio que el propio
script** salvo que se indique `COMLEGDE_BACKUP_SCRIPT`, así que hay que
transferir los tres scripts junto al bootstrap. Elige **una** de las dos
variantes siguientes; no mezcles sus comandos.

### Variante A: scripts copiados a `/tmp` (sin checkout en la VM)

```bash
scp -i <key>.pem \
  infra/lightsail/scripts/bootstrap-instance.sh \
  ubuntu@<static_ip>:/tmp/
scp -i <key>.pem \
  infra/lightsail/runtime/scripts/deploy-release.sh \
  infra/lightsail/runtime/scripts/restore-postgres.sh \
  infra/lightsail/runtime/scripts/backup-postgres.sh \
  ubuntu@<static_ip>:/tmp/
ssh -i <key>.pem ubuntu@<static_ip>

# Comprueba que están los cuatro archivos antes de ejecutar.
ls /tmp/bootstrap-instance.sh /tmp/deploy-release.sh \
  /tmp/restore-postgres.sh /tmp/backup-postgres.sh
```

En la instancia, ejecuta el comando con **todo** el entorno de
`terraform output bootstrap_command`, sustituyendo dos valores:
`COMLEGDE_BACKUP_SCRIPT='/tmp/backup-postgres.sh'` y la ruta final
`/tmp/bootstrap-instance.sh`. Los demás valores salen de Terraform:

```bash
COMLEGDE_APP_DOMAIN='<app_domain>' \
COMLEGDE_ENVIRONMENT='<environment>' \
COMLEGDE_AWS_REGION='<region>' \
COMLEGDE_STORAGE_BUCKET='<files_bucket>' \
COMLEGDE_BACKUP_BUCKET='<backups_bucket>' \
COMLEGDE_TLS_EMAIL='<tls_email>' \
COMLEGDE_DATA_DISK_DEVICE='<data_disk_device>' \
COMLEGDE_BACKUP_SCRIPT='/tmp/backup-postgres.sh' \
  sudo -E bash /tmp/bootstrap-instance.sh
```

### Variante B: desde un checkout del repositorio en la VM

Desde la **raíz del checkout**, pega tal cual el comando de
`terraform output bootstrap_command`. Ya exporta `COMLEGDE_BACKUP_SCRIPT` con la
ruta del checkout, de modo que no hay que añadirlo:

```bash
cd <checkout>
<salida de `terraform output bootstrap_command`>
```

No ejecutes nunca `sudo -E bash bootstrap-instance.sh` sin ese entorno: las
variables obligatorias faltarían y, sin `COMLEGDE_BACKUP_SCRIPT` ni el script de
respaldo junto al bootstrap, el script aborta.

El script:

1. instala PostgreSQL 17, Caddy y AWS CLI;
2. monta el disco adjunto por etiqueta `comledge-data` y lo agrega a `/etc/fstab`;
3. niega el arranque de PostgreSQL si el disco no está montado
   (`/usr/local/sbin/comledge-postgres-guard.sh`);
4. crea la base `comledge`, los roles `comledge_migrate` y `comledge_app` y
   habilita `pg_trgm`;
5. genera contraseñas y llaves JWT **en el disco**, y escribe
   `/etc/comledge/{api,db,storage,backup}.env`;
6. habilita `comledge-postgres`, `caddy`, `comledge-api` y el timer diario de
   respaldo.

Verifica:

```bash
systemctl is-active comledge-postgres caddy
sudo -u postgres psql -d comledge -c "SELECT extname FROM pg_extension;"
```

## 5. Credencial S3

Terraform crea el usuario IAM pero nunca su access key.

```bash
aws iam create-access-key --user-name <runtime_iam_user>
```

En la instancia, rellena `/etc/comledge/storage.env` (root:comledge 0640) con
ambos pares `STORAGE_*` y `AWS_*`, y reinicia:

```bash
sudo systemctl restart comledge-api
sudo systemctl start comledge-pg-backup.timer
```

Si falta la credencial, la API arranca pero las cargas prefirmadas fallan.

## 6. Desplegar un release

El release es un tar con `comledge-api`, `comledge-bootstrap-admin`, `migrate`,
`restore-postgres.sh`, `backup-postgres.sh`, `web/` y `migrations/` en la raíz.
Ejemplo de construcción:

```bash
pnpm install
pnpm nx run api:build
pnpm nx run web:build
(cd apps/api && go build -o bin/comledge-bootstrap-admin ./cmd/bootstrap-admin)
(cd apps/api && GOBIN="$PWD/bin" go install -tags postgres \
  github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3)

release_id=$(git rev-parse --short=12 HEAD)
staging=$(mktemp -d)
cp apps/api/bin/comledge-api apps/api/bin/comledge-bootstrap-admin apps/api/bin/migrate "$staging/"
cp infra/lightsail/runtime/scripts/restore-postgres.sh "$staging/"
cp infra/lightsail/runtime/scripts/backup-postgres.sh "$staging/"
cp -r apps/web/dist "$staging/web"
cp -r apps/api/internal/db/migrations "$staging/migrations"
tar -czf "/tmp/comledge-${release_id}.tar.gz" -C "$staging" .
```

El despliegue instala `restore-postgres.sh` en
`/usr/local/sbin/comledge-restore-postgres` y `backup-postgres.sh` en
`/usr/local/sbin/comledge-pg-backup.sh`, de modo que la recuperación y los
respaldos usan siempre la versión del release activo y el mismo lock de
mantenimiento.

Despliegue (en la instancia):

```bash
scp -i <key>.pem /tmp/comledge-<release_id>.tar.gz ubuntu@<static_ip>:/tmp/
ssh -i <key>.pem ubuntu@<static_ip>
sudo bash /tmp/deploy-release.sh /tmp/comledge-<release_id>.tar.gz <release_id>
```

`deploy-release.sh` ejecuta migraciones, cambia el symlink `current`, reinicia
la API, comprueba `/api/health` y revierte al release anterior si falla. **Las
migraciones no se revierten automáticamente**: deben ser compatibles con el
release anterior. Tras un despliegue correcto conserva únicamente el release
activo y el anterior (identificados por su ruta, no por antigüedad), borra
staging sobrante y los `.tar.gz` en `/tmp`; nunca toca PostgreSQL ni S3.

**Ventana de transición.** En la primera actualización de una VM que aún tiene el
`backup-postgres.sh` antiguo (sin lock), `deploy-release.sh` exige que
`comledge-pg-backup.timer` esté activo, lo detiene, confirma que quedó inactivo y
comprueba que `comledge-pg-backup.service` no esté en ejecución. Cualquier duda
—timer inactivo o no consultable, fallo al detenerlo, o servicio
`active`/`activating`/`reloading`/`deactivating`— **aborta antes de tocar
helpers, migraciones o el symlink**. Nunca interrumpe un dump en curso: debes
reintentar cuando el servicio termine.

Al terminar —con éxito o revirtiendo— vuelve a activar el timer y verifica que
quede activo. Si no puede reactivarlo, el despliegue termina con error y exige
intervención manual (revisa `systemctl status comledge-pg-backup.timer` y los
respaldos) antes de darlo por recuperado. No lances `comledge-pg-backup.service`
a mano mientras haya un despliegue en curso: el script antiguo no participa del
lock de mantenimiento.

### Despliegue por GitHub Actions

El workflow `Deploy production` (`.github/workflows/deploy.yml`) es manual
(`workflow_dispatch`) y recibe el **SHA completo** de un commit contenido en
`main`. No despliega pull requests ni ramas.

Prerrequisitos, revisados antes de habilitar el workflow:

- entorno GitHub `production` con revisores obligatorios y sin bypass;
- secreto `AWS_DEPLOY_ROLE_ARN` con el ARN del rol OIDC;
- secretos `LIGHTSAIL_SSH_PRIVATE_KEY` y `LIGHTSAIL_KNOWN_HOSTS`;
- proveedor OIDC de GitHub ya existente en la cuenta. El rol se crea con
  `github_deploy_enabled = true` en `infra/bootstrap`, usando
  `github_oidc_provider_arn` si el proveedor no es el estándar. La política
  permite solo abrir/cerrar puertos de Lightsail y leer la IP estática; no usa
  claves AWS permanentes.

El workflow reconstruye y valida el SHA, empaqueta el release, abre 22 solo para
la IP del runner, ejecuta `deploy-release.sh` y **cierra el puerto en un paso
`always()`**. Comprueba el host contra el secreto `LIGHTSAIL_KNOWN_HOSTS`, nunca
con `StrictHostKeyChecking=no`. El despliegue manual de esta sección sigue siendo
la vía de recuperación si el runner o AWS fallan antes de limpiar el puerto.

### Actualizar producción existente

Para desplegar sobre la VM ya en producción, no para la primera instalación. El
deploy se hace **después** de que el código esté revisado, versionado e integrado
en `main`; el release se construye **fuera de Lightsail**, porque la VM de 1 GiB
no compila Go ni Vite.

> **CI y despliegue.** Jenkins valida pull requests y `main`; el check
> `continuous-integration/jenkins/pr-head` es obligatorio para fusionar y `main`
> publica `continuous-integration/jenkins/branch`. El despliegue de producción
> se ejecuta manualmente desde el workflow `Deploy production` con un SHA
> integrado en `main`; ese workflow repite la validación completa con
> `--skip-nx-cache` antes de empaquetar. También se conserva el procedimiento
> manual de esta sección como recuperación. El gate sigue siendo la revisión
> humana: no interpretes la ausencia de checks como aprobación.

1. Validar y construir en tu máquina. Con todos los cambios versionados y el
   árbol limpio:

   ```bash
   pnpm nx run-many -t lint,typecheck,build,test
   # Cambia el spec por el flujo afectado; este release usa:
   pnpm nx run web-e2e:e2e -- tests/article-resources.spec.ts
   git status -sb
   git rev-parse HEAD
   ```

   `pnpm nx run-many` selecciona todos los proyectos que declaran esos targets:
   `api`, `web` e `infra`; `api` no tiene `typecheck`. El E2E de Playwright es
   aparte y no forma parte de `test`. Enumerar varios targets no impone una
   secuencia global entre ellos; Nx solo respeta los `dependsOn` declarados. Para
   limitar la validación a las aplicaciones usa `--projects=api,web`. Si
   `apps/web-e2e/test-results` no es escribible (por ejemplo, porque pertenece a
   `root` de una ejecución anterior), pásale `--output=/tmp/pw-results` en lugar
   de borrarlo con privilegios. No hagas cambios de contraseña ni de datos sobre
   la base de producción para validar el flujo: usa una base desechable y una
   cuenta de prueba.

   ```bash
   pnpm nx run api:build
   pnpm nx run web:build
   (cd apps/api && go build -o bin/comledge-bootstrap-admin ./cmd/bootstrap-admin)
   (cd apps/api && GOBIN="$PWD/bin" go install -tags postgres \
     github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3)
   ```

   La relación entre targets, caché y proyectos afectados está en
   [`docs/guidelines/nx-workspace.md`](../guidelines/nx-workspace.md).

2. Empaquetar el release con el SHA de `main` ya publicado. El ID debe ser nuevo:
   el script rechaza uno que ya exista en `/opt/comledge/releases`.

   ```bash
   release_id=$(git rev-parse --short=12 HEAD)
   staging=$(mktemp -d)
   cp apps/api/bin/comledge-api apps/api/bin/comledge-bootstrap-admin \
     apps/api/bin/migrate "$staging/"
   cp infra/lightsail/runtime/scripts/restore-postgres.sh "$staging/"
   cp infra/lightsail/runtime/scripts/backup-postgres.sh "$staging/"
   cp -r apps/web/dist "$staging/web"
   cp -r apps/api/internal/db/migrations "$staging/migrations"
   tar -czf "/tmp/comledge-${release_id}.tar.gz" -C "$staging" .
   tar -tzf "/tmp/comledge-${release_id}.tar.gz"
   rm -rf "$staging"
   ```

   El tar debe contener esos archivos en su raíz, además de `web/index.html` y
   `migrations/`. No incluir `.env`, `first-admin.env`, `*.tfvars` ni claves.

3. Comprobar cuenta y estado remoto. Terraform y AWS CLI usan el mismo perfil
   `coen`; `--profile` en un comando `aws` no configura las llamadas de Terraform.

   ```bash
   export AWS_PROFILE=coen
   aws sts get-caller-identity
   terraform -chdir=infra/lightsail init
   terraform -chdir=infra/lightsail plan -out=tfplan
   ```

   Antes de abrir SSH el plan debe mostrar **ningún cambio**. Si propone crear,
   reemplazar o destruir recursos, detente.

4. Abrir SSH **solo temporalmente**. En `infra/lightsail/terraform.tfvars` (no
   versionado) pon tu IP pública `/32` en `ssh_allowed_cidrs`, revisa que el plan
   **solo** abra el puerto 22 y aplícalo:

   ```bash
   terraform -chdir=infra/lightsail plan -out=tfplan
   terraform -chdir=infra/lightsail apply tfplan
   terraform -chdir=infra/lightsail output -raw static_ip
   ```

5. Copiar el tar **y la versión nueva de `deploy-release.sh`** (no reutilices un
   script antiguo que haya quedado en la VM) y desplegar:

   ```bash
   scp -i ~/.ssh/comledge-deploy.pem \
     infra/lightsail/runtime/scripts/deploy-release.sh \
     "/tmp/comledge-${release_id}.tar.gz" \
     ubuntu@<static_ip>:/tmp/
   ssh -i ~/.ssh/comledge-deploy.pem ubuntu@<static_ip> \
     "sudo bash /tmp/deploy-release.sh /tmp/comledge-${release_id}.tar.gz ${release_id}"
   ```

   `deploy-release.sh` exige el timer de backups activo, **aborta si hay un backup
   en curso** (no espera a que termine) y toma el lock de mantenimiento antes de
   migrar. Si informa timer inactivo, backup en ejecución o lock ocupado, detente
   y diagnostica; no te saltes el preflight. Las migraciones no se revierten
   automáticamente.

6. Verificar: `current` apunta al SHA desplegado, `/api/health`, login y el flujo
   afectado; en la VM, estado de la API, timer y respaldos. `/api/health` por sí
   solo no demuestra nada de eso: recorre el flujo del release con una cuenta y
   contenido de prueba autorizados. Para este release, sigue la subsección
   «Migración 000015, adjuntos y enlaces»; el caso de contraseña está en
   «Migración 000014 y tokens de acceso».
   Tras un despliegue correcto quedan el release activo y el anterior; la poda no
   borra PostgreSQL ni S3. El script elimina el `.tar.gz` que acaba de desplegar
   de `/tmp` (y lo conserva solo si el preflight aborta antes de mutar), pero no
   limpia tarballs antiguos de otras ejecuciones ni directorios `.attempt-*`. No
   borres releases, `.attempt-*`, `comledge_previous` ni respaldos a mano.

### Migración 000014 y tokens de acceso

El release incluye `000014_user_credential_version`, que agrega
`users.credential_version` (`DEFAULT 0`) y hace que login y refresh emitan access
tokens con la versión de credencial; el verificador rechaza cualquier token cuya
versión no coincida con la almacenada. Consecuencias operativas:

- Los access tokens emitidos **antes** del despliegue siguen siendo válidos
  mientras la cuenta esté en versión 0. En cuanto el usuario cambia o rota su
  contraseña (versión ≥ 1), sus tokens anteriores dejan de servir de inmediato,
  sin esperar a que expiren.
- Un cambio de contraseña concurrente con un login o refresh ya no puede dejar un
  refresh token utilizable; verifícalo con el smoke de contraseña de esta
  subsección.
- **Rollback:** `deploy-release.sh` no revierte migraciones. La columna con
  `DEFAULT 0` es compatible con el binario anterior, pero ese binario **no
  comprueba `credential_version`**, así que volver atrás reactivaría access
  tokens ya emitidos. No ejecutes el `down` de `000014` como rollback rutinario:
  borra el estado de invalidación. Si un despliegue fallido obliga a volver al
  binario anterior, revisa si hubo cambios de contraseña durante la ventana y, si
  necesitas invalidación estricta, rota las llaves JWT de acceso o restaura un
  punto anterior en coordinación, en lugar de degradar la migración.

Para el smoke de contraseña, con una cuenta de prueba autorizada abre Perfil,
cambia la contraseña, comprueba que el login anterior deja de servir, que la
contraseña nueva funciona y que un access token previo recibe 401. No hagas
cambios de contraseña ni de datos sobre la base de producción para validar el
flujo: usa una base desechable y una cuenta de prueba.

### Migración 000015, adjuntos y enlaces

El release incluye `000015_article_external_links`, que crea
`article_external_links` y dos índices; no modifica columnas existentes. Los
adjuntos usan `ARTICLE_ATTACHMENT_MAX_BYTES` (25 MiB por defecto si no se define
en `/etc/comledge/api.env`); las imágenes inline conservan
`STORAGE_MAX_UPLOAD_BYTES` (10 MiB por defecto). La página del artículo muestra
el límite efectivo que expone la API.

Smoke con una cuenta y contenido de prueba autorizados:

- adjuntar un PDF pequeño desde la página del artículo y descargarlo; S3 debe
  forzar la descarga;
- añadir un enlace HTTPS, abrirlo en pestaña nueva y comprobar que un lector no ve
  controles de alta o borrado;
- comprobar que se rechaza localmente un archivo de más de 25 MiB y una URL sin
  HTTPS;
- confirmar que insertar y visualizar una imagen inline sigue funcionando.

Si la subida falla antes de confirmar, revisa el CORS del bucket (`PUT` y `GET`
desde `https://<app_domain>`) y los logs de la API. No cambies límites en caliente
sin repetir el smoke.

**Rollback:** `000015` es aditiva. Déjala aplicada al volver al binario anterior;
ese binario ignora la tabla. Ejecutar su `down` borra los enlaces guardados y el
índice de adjuntos, así que no es un rollback rutinario.

### Migración 000016, título y slug

El release incluye `000016_article_identity`, que agrega `articles.metadata_revision`,
crea `article_slug_routes` con sus rutas históricas y un trigger de sincronización.
Es aditiva y el binario anterior conserva los datos, pero **no resuelve URLs
históricas** porque desconoce la tabla. **No ejecutes su `down`**: eliminaría el
historial de URLs. Ante un rollback, mantén la tabla y programa un release
correctivo.

Smoke con una cuenta y artículo de prueba autorizados: cambia solo el slug y
comprueba que la URL anterior abre el artículo y termina en el slug canónico;
cambia solo el título y confirma que requiere publicar cuando el tipo lo exige;
intenta un slug ya usado y verifica el conflicto; comprueba que un lector no ve
la acción de edición de identidad.

7. **Cerrar SSH siempre**, incluso si el despliegue falla. Devuelve
   `ssh_allowed_cidrs = []`, revisa que el plan **solo** cierre el puerto 22 y
   aplícalo:

   ```bash
   terraform -chdir=infra/lightsail plan -out=tfplan
   terraform -chdir=infra/lightsail apply tfplan
   ```

8. Auditar costos: una sola instancia, el disco de datos previsto y la IP estática
   **adjunta**; sin discos, snapshots, IP huérfanas ni buckets de prueba sobrantes.
   No uses `terraform destroy` ni borres recursos protegidos para reducir el gasto;
   si aparece un recurso facturable inesperado, investígalo antes de eliminarlo.

### Primer superadministrador

La base nueva no tiene usuarios. Copia `first-admin.env.example` a
`first-admin.env`, rellénalo y transfiérelo como secreto temporal antes de
desplegar:

```bash
scp -i <key>.pem first-admin.env ubuntu@<static_ip>:/tmp/first-admin.env
ssh -i <key>.pem ubuntu@<static_ip> \
  "sudo install -o root -g root -m 0600 /tmp/first-admin.env /etc/comledge/first-admin.env && rm -f /tmp/first-admin.env"
```

`deploy-release.sh` ejecuta `comledge-bootstrap-admin` después de las
migraciones: si la base está vacía crea el usuario con `system.admin` directo y
auditoría; si ya existe un superadmin activo no cambia nada y **no lee la
contraseña**. La API repite la comprobación en cada arranque (`ExecStartPre`),
de modo que recrear la VM con el disco existente no duplica ni restablece la
cuenta.

Verifica el login sobre HTTPS y el grant directo; después **retira el archivo de
la VM**:

```bash
sudo rm -f /etc/comledge/first-admin.env
sudo systemctl restart comledge-api
```

El reinicio debe seguir siendo saludable sin el archivo. No coloques este
archivo en Git, Terraform, S3 ni en el release.

## 7. Verificación en línea

Con el registro `A` propagado:

```bash
curl -fsS https://comledge.coen.mx/api/health
curl -fsSI https://comledge.coen.mx/
```

Comprueba en el navegador: login, una ruta profunda de la SPA, y una carga y
descarga de adjunto prefirmada contra S3.

### Diagnóstico TLS

Caddy emite el certificado automáticamente cuando el registro `A` ya resuelve.
Si el navegador da `ERR_SSL_PROTOCOL_ERROR` con el DNS correcto, revisa los
logs antes de cambiar nada:

```bash
sudo systemctl status caddy --no-pager
sudo journalctl -u caddy --since "2 hours ago" --no-pager | grep -iE 'acme|tls|certificate|error'
```

Let's Encrypt puede responder `HTTP 404 Certificate not found` de forma
transitoria aunque el reto se haya validado: Caddy falla el intento y espera
mucho antes de reintentar, aunque el certificado ya exista. En ese caso **no**
cambies el Caddyfile ni el firewall; fuerza un reintento de emisión:

```bash
sudo systemctl daemon-reload
sudo systemctl reload caddy
sudo journalctl -u caddy --since "2 minutes ago" --no-pager | grep -i 'certificate obtained'
```

Verifica sin `-k` (un certificado autofirmado no cuenta):

```bash
curl -fsS -o /dev/null -w '%{http_code}\n' https://comledge.coen.mx/api/health
echo | openssl s_client -connect comledge.coen.mx:443 -servername comledge.coen.mx 2>/dev/null |
  openssl x509 -noout -subject -issuer -dates
```

No reinicies Caddy en bucle: cada intento fallido consume límites de la CA.

## 8. Respaldos y restauración

El timer `comledge-pg-backup.timer` ejecuta `comledge-pg-backup.sh` a las 04:15
UTC y sube `s3://<backups_bucket>/postgres/comledge-<timestamp>.dump`. El ciclo
de vida expira los objetos después de `backup_retention_days`.

```bash
systemctl list-timers comledge-pg-backup.timer
sudo systemctl start comledge-pg-backup.service
aws s3 ls s3://<backups_bucket>/postgres/ --human-readable
```

**No hay alarma externa.** La verificación es operativa y obligatoria:
**revisa a diario** (y tras cada recreación de la VM o despliegue) que el timer
sigue activo, que el último `comledge-pg-backup.service` terminó en éxito y que
existe un objeto reciente:

```bash
systemctl is-active comledge-pg-backup.timer
systemctl show comledge-pg-backup.service -p Result
journalctl -u comledge-pg-backup.service --since '2 days ago' --no-pager | tail
```

Si el timer está inactivo o el último resultado no es `success`, ejecuta el
servicio, revisa `journalctl` y corrige antes de dar por buenos los respaldos.

**Prueba de restauración (drill).** Hazla en un PostgreSQL aislado, nunca sobre
la base `comledge` real:

```bash
pnpm nx run infra:test-integration
```

También puedes validar un respaldo real **sin modificarlo** con el script, que
solo descarga, comprueba el manifiesto y el espacio libre:

```bash
sudo /usr/local/sbin/comledge-restore-postgres \
  s3://<backups_bucket>/postgres/comledge-<timestamp>.dump
```

**Reemplazar la base productiva (recuperación real).** Solo tras aceptar
explícitamente que el respaldo puede ser anterior a las últimas escrituras
(RPO). El script restaura en una base temporal, detiene la API y cambia los
nombres; conserva la original como `comledge_previous`:

```bash
sudo /usr/local/sbin/comledge-restore-postgres --replace-production \
  s3://<backups_bucket>/postgres/comledge-<timestamp>.dump
```

Tras verificar, **revisa la diferencia** entre `comledge_previous` y la base
nueva y solo entonces elimínala para liberar espacio:

```bash
sudo -u postgres psql -c 'DROP DATABASE comledge_previous'
```

Un `pg_restore` de prueba en un PostgreSQL compatible valida además que la
migración futura a RDS es viable.

## 9. Recrear la instancia

Si se destruye la VM:

1. `terraform apply` vuelve a crear la instancia, la IP es la misma y el disco
   conserva los datos. Si además hubo que recrear el disco, restaura desde S3.
2. Reaplica el bootstrap; reutiliza contraseñas y llaves JWT del disco.
3. `deploy-release.sh` con el último release.
4. Rellena `/etc/comledge/storage.env` con una access key nueva y rota la
   anterior.
5. Verifica `/api/health` y un login.

## 10. Migrar PostgreSQL a RDS (futuro)

La API ya admite TLS verificado y no requiere cambios de código.

1. Crea una instancia RDS PostgreSQL privada con `pg_trgm` disponible,
   `publicly_accessible = false` y `deletion_protection`.
2. Abre 5432 solo desde la VPC/peering autorizado; no la expongas a Internet.
3. En una ventana de mantenimiento, detén escrituras (`systemctl stop comledge-api`)
   y genera un dump consistente con `comledge-pg-backup.sh` o `pg_dump -Fc`.
4. Restaura el dump en RDS.
5. Actualiza `/etc/comledge/db.env` (`DB_HOST`, `DB_SSLMODE=verify-full`,
   `DB_SSLROOTCERT=/etc/comledge/rds-ca.pem`) y reinicia la API.
6. Verifica `/api/health` y un flujo real. **Conserva el disco y el dump**
   hasta confirmar el cambio.

## 11. Costos y cuenta

- El Budget de la cuenta COEN avisa al 50/80/100 %. No bloquea el gasto.
- Activa las etiquetas de costos en Billing después del primer `apply`.
- Revisa el costo total (Lightsail + disco + S3 + transferencia), no solo la VM.
