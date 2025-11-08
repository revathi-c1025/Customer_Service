build:
	go build -o bin/customer ./src/cmd/main

run:
	PORT=8080 DB_HOST=localhost DB_USER=user DB_PASS=pass DB_NAME=db ./bin/customer

docker-build:
	docker build -t customer .

docker-run:
	docker-compose up
