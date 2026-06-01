.PHONY: build run dev test clean docker

build:
	go build -o bin/redfish-server ./cmd/server/

run: build
	./bin/redfish-server

dev:
	go run ./cmd/server/

test:
	curl -s http://localhost:8443/redfish/v1 | python3 -m json.tool

docker:
	docker compose up --build -d

clean:
	rm -rf bin/
