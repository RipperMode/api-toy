run:
	go run ./cmd/api

migrate:
	go run ./cmd/api -migrate-only # (or keep the startup migration you have)

lint:
	golangci-lint run

test:
	go test ./...

curl:
	curl.exe http://localhost:8080/ping
