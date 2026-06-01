.PHONY: build run start dev test clean docker

build:
	go build -o bin/redfish-server .

run: build
	./bin/redfish-server serve

start:
	go run main.go serve

dev:
	go run . serve

test:
	curl -s http://localhost:8443/redfish/v1 | python3 -m json.tool

docker:
	docker build --network=host --load -t go-redfish-server . && docker compose up -d

clean:
	rm -rf bin/
