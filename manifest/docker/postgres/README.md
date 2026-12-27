# Clavis PostgreSQL dev image

Plain PostgreSQL 16 image for local development. Clavis
baseline does not require project-specific PostgreSQL extensions such as Apache
AGE, pgvector, pg_trgm, or pgcrypto.

Local container convention:

```bash
docker build -t clavis-postgres:16 manifest/docker/postgres
docker run -d --name clavis-pg \
  -e POSTGRES_DB=clavis \
  -e POSTGRES_USER=clavis \
  -e POSTGRES_PASSWORD=secret \
  -p 55432:5432 \
  -v clavis-pg-data:/var/lib/postgresql/data \
  clavis-postgres:16
```
