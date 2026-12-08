build:
	mkdir -p bin
	go build -o bin/reverse-proxy .

run:
	go run .