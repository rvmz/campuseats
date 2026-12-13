.PHONY: build test

DB_URL = $(DATABASE_URL)

build:
	go build ./...

test:
	go test ./...

exportall:
	export DATABASE_URL=postgres://campuseats:campuseats@localhost:5432/campuseats?sslmode=disable

goose-status: exportall
	~/go/bin/goose -dir migrations postgres "$(DB_URL)" status

goose-up: exportall
	~/go/bin/goose -dir migrations postgres "$(DB_URL)" up

goose-down: exportall
	~/go/bin/goose -dir migrations postgres "$(DB_URL)" down

docker-init:
	docker run -d --name campuseats-pg 	\
		-e POSTGRES_USER=campuseats 	\
		-e POSTGRES_PASSWORD=campuseats	\
		-e POSTGRES_DB=campuseats 		\
		-p 5432:5432 postgres:16		\

docker-up:
	docker start campuseats-pg

