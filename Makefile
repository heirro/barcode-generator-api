.PHONY: dev run build test up down restart logs deploy

# Local development
dev:
	air

run:
	go run main.go

build:
	go build -o barcode-api .

test:
	go test ./... -v

# Docker Compose
up:
	docker compose up -d --build

down:
	docker compose down

restart:
	docker compose restart

logs:
	docker compose logs -f

# Deploy: build image dan jalankan di background
deploy: test up
	@echo "Deployed. Logs:"
	docker compose logs --tail=20
