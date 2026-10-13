# Infraestructura

Comledge producción vive en una sola instancia Amazon Lightsail reemplazable.
La información no depende de esa instancia:

- **PostgreSQL** se ejecuta en un **disco Lightsail adjunto** (`comledge-data`),
  que sobrevive al borrado de la instancia.
- **Los adjuntos de artículos** y los **respaldos de PostgreSQL** viven en
  buckets S3 privados, versionados y cifrados.
- Las **llaves JWT** y las contraseñas generadas de PostgreSQL también viven en
  el disco adjunto, para que una instancia nueva reutilice la misma identidad.

El subdominio `comledge.coen.mx` se configura **fuera de AWS**. Terraform expone
la IP estática en el output `static_ip`; no se crea Route 53.

## Topología

```text
Internet
   |
   +--> comledge.coen.mx --(A externo)--> IP estática Lightsail
                                              |
                                              +-> Caddy :443
                                                    +-> /api/*  -> API Go :8000 (systemd)
                                                    +-> resto   -> SPA /opt/comledge/current/web
                                              |
                                              +-> PostgreSQL 17 en /mnt/comledge-data (disco adjunto)
                                              +-> S3: adjuntos (prefirmado desde el navegador)
                                              +-> S3: respaldos pg_dump diarios
```

El disco y los buckets tienen `prevent_destroy`. La instancia se puede reemplazar.

## Costo estimado

La cuenta es **exclusiva de COEN**, así que el presupuesto de AWS Budgets cubre
el total de la cuenta.

| Recurso | Estimado |
|---|---|
| Lightsail 1 GB (`micro_3_0`) | USD 7/mes |
| Disco 8 GB (`data_disk_size_gb = 8`) | USD 0.80/mes |
| S3 adjuntos + respaldos (uso pequeño) | < USD 1/mes |
| Transferencia (incluida en el bundle) | incluida |

Antes de aplicar, revisa el precio vigente de la región y convierte a MXN con
tipo de cambio e impuestos. La cuota base de Lightsail **no** incluye S3 ni
sobrecostos.

## Cuenta y facturación

1. Crea/usa la **cuenta AWS exclusiva de COEN** y configura en Billing la
   **tarjeta** acordada. La tarjeta no se guarda en el repositorio ni en
   Terraform.
2. Las credenciales de Terraform deben apuntar a esa cuenta:
   `expected_aws_account_id` (12 dígitos) hace fallar el `plan` si no coincide.
3. Tras el primer `apply`, activa en **Billing > Cost allocation tags** las
   claves `Organization`, `Project`, `Environment`, `CostCenter` y `ManagedBy`.
   Crear la etiqueta no basta para los reportes de costos.
4. Terraform crea un **AWS Budget** mensual con avisos al 50 %, 80 % y 100 %
   (real y previsto). Un Budget **alerta**, no limita el gasto.

Todas las etiquetas comunes se definen en `local.common_tags`:
`Organization=coen`, `Project=comledge`, `Environment=production`,
`CostCenter=coen-comledge`, `ManagedBy=terraform`.

## Primer despliegue

Detalle completo en
[`docs/runbooks/production-lightsail.md`](../docs/runbooks/production-lightsail.md).

```bash
# 1. Backend remoto de Terraform
cd infra/bootstrap
cp terraform.tfvars.example terraform.tfvars   # ajusta cuenta y bucket
terraform init -backend=false
terraform plan -out=tfplan
terraform apply tfplan
cp backend.s3.tf.example backend.tf
terraform init -migrate-state -backend-config=...

# 2. Infraestructura de producción
cd ../lightsail
cp terraform.tfvars.example terraform.tfvars   # ajusta cuenta, AZ, key pair, email
terraform init -backend-config=...
terraform fmt -check
terraform validate
terraform plan -out=tfplan
terraform apply tfplan
```

3. Configura el registro `A` de `comledge.coen.mx` con el output `static_ip`.
4. Copia el repositorio a la instancia y ejecuta el comando `bootstrap_command`.
5. Crea la access key del usuario `runtime_iam_user` y rellena
   `/etc/comledge/storage.env` en la instancia (nunca en Git).
6. Despliega un release con `infra/lightsail/runtime/scripts/deploy-release.sh`.

## Consultas locales

```bash
terraform -chdir=infra/bootstrap fmt -check
terraform -chdir=infra/bootstrap init -backend=false && terraform -chdir=infra/bootstrap validate
terraform -chdir=infra/lightsail fmt -check
terraform -chdir=infra/lightsail init -backend=false && terraform -chdir=infra/lightsail validate
bash -n infra/lightsail/scripts/bootstrap-instance.sh
bash -n infra/lightsail/runtime/scripts/deploy-release.sh
bash -n infra/lightsail/runtime/scripts/restore-postgres.sh
```

## Límites y migración futura

- El disco protege contra borrar la instancia, pero PostgreSQL se detiene hasta
  que una instancia nueva lo reanexa. Los respaldos en S3 cubren la pérdida del
  disco con un RPO igual a la frecuencia del respaldo (diaria).
- `deploy-release.sh` no revierte migraciones de base de datos. Toda migración
  debe ser compatible con el release anterior.
- Para migrar PostgreSQL a RDS, sigue la sección de migración del runbook.
  Con `DB_SSLMODE=verify-full` y `DB_SSLROOTCERT` la API apunta a RDS sin
  cambios de código.
- El disco y ambos buckets tienen `prevent_destroy`: un `terraform destroy`
  falla a propósito. Para desmontar la instalación hay que quitar esa
  protección de forma explícita y respaldar antes.
