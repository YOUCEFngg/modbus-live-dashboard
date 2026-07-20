.PHONY: build run docker clean

build:
	go build -o bin/dashboard cmd/dashboard/main.go
	go build -o bin/simulator cmd/simulator/main.go

run:
	go run cmd/dashboard/main.go

sim:
	go run cmd/simulator/main.go

docker:
	docker-compose up --build

clean:
	rm -rf bin/
	docker-compose down