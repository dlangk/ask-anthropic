.PHONY: build install release clean

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o ask-anthropic

install:
	CGO_ENABLED=0 go install -ldflags="-s -w" -trimpath

release: clean
	mkdir -p bin
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o bin/ask-anthropic-darwin-amd64
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o bin/ask-anthropic-darwin-arm64
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o bin/ask-anthropic-linux-amd64
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o bin/ask-anthropic-windows.exe

clean:
	rm -f ask-anthropic
	rm -rf bin/
