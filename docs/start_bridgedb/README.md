# Start Bridge DB

docker compose -f docker-compose.bridge-db.yml up -d

# Migrate bridge DB

At the root of the project, run the following command to migrate the Bridge DB schema:

```
export PG_URL="postgresql://bridge_user:bridge_password@localhost:5434/bridge_db"
go run -tags migrate cmd/app/main.go
```

Drop db:

```
psql -h localhost -p 5434 -U bridge_user -d bridge_db -f db/migrations/000001_create_bridge_tables.down.sql
```
