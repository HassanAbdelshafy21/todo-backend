.PHONY: run migrate docker clean

run:
	./scripts/run.sh

migrate:
	go run ./scripts/migrate.go

docker:
	docker-compose up --build

clean:
	rm -rf data/