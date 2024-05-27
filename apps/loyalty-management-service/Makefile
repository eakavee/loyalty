bundle: clean build

build:
	go build -o ./dist/bin

test:
	go vet ./...
	go test ./...

format:
	go fmt ./...

clean:
	rm -rf dist
