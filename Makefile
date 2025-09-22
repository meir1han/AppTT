.PHONY: build run test docker-build docker-up docker-down clean

build:
	go build -o bin/main .

run:
	go run .

test:
	go test -v ./...

test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

test-with-db:
	docker-compose --profile testing up -d postgres_test
	sleep 5
	SKIP_DB_TESTS=false go test -v ./...
	docker-compose --profile testing down

docker-build:
	docker build -t employee-service .

docker-up:
	docker-compose up -d --build

docker-down:
	docker-compose down

docker-clean:
	docker-compose down -v
	docker system prune -f

logs:
	docker-compose logs -f app

restart:
	docker-compose restart app

fmt:
	go fmt ./...

lint:
	golangci-lint run

deps:
	go mod download
	go mod tidy

clean:
	rm -f bin/*
	rm -f coverage.out coverage.html
	docker-compose down -v