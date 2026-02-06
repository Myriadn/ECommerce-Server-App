run:
	go run main.go

sync:
	go mod tidy
	make run
