# URLs locales

| Servicio | URL | Arranque |
|---|---|---|
| Web | http://localhost:5173 | `pnpm nx serve web` |
| API | http://localhost:8000 | `pnpm nx serve api` |
| PostgreSQL | localhost:5432 | Incluido en `api:serve` |
| Adminer | http://localhost:8080 | Manual (ver abajo) |
| MinIO S3 API | http://localhost:9000 | Incluido en `api:serve` |
| MinIO console | http://localhost:9001 | Incluido en `api:serve` |

`pnpm nx serve api` arranca API, PostgreSQL, MinIO y el inicializador del bucket.
Adminer no forma parte de esa selección:

```bash
docker compose --env-file apps/api/.env -f .docker/compose.yml up -d adminer
```

El flujo principal de desarrollo usa `pnpm nx serve api` y `pnpm nx serve web`, o
ambos en paralelo con `pnpm dev`. Consulta
[`local-development.md`](local-development.md) para migraciones, seed y pruebas.
