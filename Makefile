BINARY_NAME=dns_resolver
ARGS ?= gemini.google.com

build:
	go build -o ${BINARY_NAME} main.go dns.go

run:
	go run main.go dns.go ${ARGS}

clean:
	go clean
	rm -f ${BINARY_NAME}
