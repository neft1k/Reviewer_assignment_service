GOOSE_DRIVER=postgres
GOOSE_DBSTRING=postgres://karim:pass@localhost:5432/db?sslmode=disable
MIGRATIONS_DIR=internal/db/migrations

migrate-up:
	goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" up

migrate-down:
	goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" down

migrate-status:
	goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" status

migrate-create:
	goose -dir $(MIGRATIONS_DIR) create new_migration sql

psql:
	PGPASSWORD=pass psql -h localhost -p 5432 -U karim -d db
