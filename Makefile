# Database configuration

db_create_migration:
	migrate create -ext sql -dir db/migrations -seq create_features_table
	migrate create -ext sql -dir db/migrations -seq create_features_trigger

db_migrate_up:
	migrate -path db/migrations -database 'postgres://user:password@localhost:5432/feature_flag?sslmode=disable' up

db_migrate_down:
	migrate -path db/migrations -database 'postgres://user:password@localhost:5432/feature_flag?sslmode=disable' down