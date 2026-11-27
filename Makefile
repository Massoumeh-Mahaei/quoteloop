-include .env
export
run:
	cd backend && go build -o bin/api ./cmd/api && ./bin/api