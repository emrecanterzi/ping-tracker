DB_URL=postgres://pingtracker:pingtracker@localhost:5432/ping-tracker?sslmode=disable

migrate_up:
	migrate -path migrations -database "$(DB_URL)" up

migrate_down:
	migrate -path migrations -database "$(DB_URL)" down

migrate_force:
	migrate -path migrations -database "$(DB_URL)" force $(version)

dev:
	air & cd frontend && npm run dev

run:
	go run cmd/main.go & cd frontend && npm run dev