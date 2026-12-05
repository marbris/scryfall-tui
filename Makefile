APP=ttr
VERSION=11.1.1
LDFLAGS=-ldflags "-X main.version=$(VERSION)"

build:
	go build $(LDFLAGS) -o $(APP) .

all: linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 windows-amd64

linux-amd64:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o dist/$(APP)-linux-amd64 .

linux-arm64:
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o dist/$(APP)-linux-arm64 .

darwin-amd64:
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o dist/$(APP)-darwin-amd64 .

darwin-arm64:
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o dist/$(APP)-darwin-arm64 .

windows-amd64:
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o dist/$(APP)-windows-amd64.exe .

clean:
	rm -rf dist/ $(APP)

# check is the round's checks. Tests run in a random order each time, so a
# test that leans on another's leftovers fails here rather than one day at
# random; a failure prints its -test.shuffle seed to run that order again.
check:
	@test -z "$$(gofmt -l internal/)" || { gofmt -l internal/; echo "gofmt: the files above need formatting"; exit 1; }
	go vet ./...
	go test -shuffle=on ./...
	$(MAKE) build

.PHONY: build all clean check linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 windows-amd64
