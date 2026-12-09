build:
	mkdir -p bin
	go build -o bin/reverse-proxy .

run:
	go run .

test-targets:
	python3 -m http.server 3000 --bind 127.0.0.1