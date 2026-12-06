.PHONY: ui build build-linux-amd64 build-linux-386 build-windows-amd64 build-windows-386 build-darwin-amd64 build-darwin-arm64 build-linux-arm64 build-all test bench clean

BINARY := stratum

ui:
	cd web && npm install --no-audit --no-fund && npx tsc --noEmit && npm run build

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ./bin/$(BINARY) .

build-linux-amd64:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ./bin/$(BINARY)-linux-amd64 .

build-linux-386:
	CGO_ENABLED=0 GOOS=linux GOARCH=386 go build -trimpath -ldflags="-s -w" -o ./bin/$(BINARY)-linux-386 .

build-windows-amd64:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H=windowsgui" -o ./bin/$(BINARY)-windows-amd64.exe .

build-windows-386:
	CGO_ENABLED=0 GOOS=windows GOARCH=386 go build -trimpath -ldflags="-s -w -H=windowsgui" -o ./bin/$(BINARY)-windows-386.exe .

build-darwin-amd64:
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ./bin/$(BINARY)-darwin-amd64 .

build-darwin-arm64:
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ./bin/$(BINARY)-darwin-arm64 .

build-linux-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ./bin/$(BINARY)-linux-arm64 .

build-all: build-linux-amd64 build-linux-386 build-windows-amd64 build-windows-386 build-darwin-amd64 build-darwin-arm64 build-linux-arm64

test:
	go test -race ./...

bench:
	go test -run=^$$ -bench=. -benchmem -count=3 \
		./internal/bitfield ./internal/piecepicker ./internal/piecedownloader \
		./internal/piececache ./internal/verifier ./internal/bufferpool

clean:
	rm -rf ./bin
