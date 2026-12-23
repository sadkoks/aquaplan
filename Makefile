.PHONY: proto tidy test coverage up down logs seed-demo

export PATH := $(PATH):$(shell go env GOPATH)/bin
export GOTOOLCHAIN := local

proto:
	@mkdir -p internal/pb
	protoc -I api/proto \
		--go_out=internal/pb --go_opt=module=github.com/aquariumcare/planner/internal/pb \
		--go-grpc_out=internal/pb --go-grpc_opt=module=github.com/aquariumcare/planner/internal/pb \
		api/proto/aquarium/v1/aquarium.proto \
		api/proto/schedule/v1/schedule.proto

tidy:
	go mod tidy

test:
	go test ./... -count=1

# Покрытие бизнес-логики (без cmd и generated pb). Цель: >= 85%.
coverage:
	go test ./internal/domain ./internal/pkg/... ./internal/aquarium ./internal/schedule \
		-covermode=atomic -coverprofile=coverage.out
	@go tool cover -func=coverage.out | tail -n 1
	@go tool cover -html=coverage.out -o coverage.html
	@echo "HTML: coverage.html"

up:
	docker compose up --build -d

down:
	docker compose down -v

logs:
	docker compose logs -f aquarium-service schedule-service

seed-demo:
	@echo "Демо-данные создаются aquarium-service при SEED_ON_START=true"
