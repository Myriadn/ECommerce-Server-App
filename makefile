BINARY_NAME=e-commerce-ubuntu

run:
	go run main.go

sync:
	go mod tidy
	make run

build:
	GOOS=linux GOARCH=amd64 go build -o $(BINARY_NAME) main.go
