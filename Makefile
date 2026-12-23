BINARY_NAME := weblinter
MAIN_PATH   := .

.PHONY: help build run test cover lint fmt tidy docs docs-check new-rule clean compile

## help: Show available commands
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed -e 's/## //'

## build: Compile the binary into bin/
build:
	go build -o bin/$(BINARY_NAME) $(MAIN_PATH)

## run: Lint the fixture site (pass ARGS="..." for extra flags)
run:
	go run $(MAIN_PATH) testdata/fixture-site $(ARGS)

## test: Run all tests with race detection
test:
	go test -race ./...

## cover: Run tests and write coverage.html
cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

## lint: Run golangci-lint (https://golangci-lint.run)
lint:
	golangci-lint run

## fmt: Format code
fmt:
	gofmt -w .

## tidy: Format code and clean up dependencies
tidy: fmt
	go mod tidy

## docs: Regenerate the rules table in README.md
docs:
	go run ./tools/rulesdoc

## docs-check: Fail if the README rules table is out of date
docs-check:
	go run ./tools/rulesdoc -check

## new-rule: Scaffold a rule, e.g. make new-rule RULE=seo/my-rule ARGS='-description "..."'
new-rule:
	@test -n "$(RULE)" || (echo 'usage: make new-rule RULE=<category>/<name> ARGS='"'"'-description "..."'"'" && exit 1)
	go run ./tools/newrule $(ARGS) $(RULE)

## clean: Remove build and coverage output
clean:
	rm -rf bin/ dist/ coverage.out coverage.html

## compile: Cross-compile for Linux, macOS and Windows into bin/
compile:
	GOOS=linux   GOARCH=amd64 go build -o bin/$(BINARY_NAME)-linux-amd64 $(MAIN_PATH)
	GOOS=linux   GOARCH=arm64 go build -o bin/$(BINARY_NAME)-linux-arm64 $(MAIN_PATH)
	GOOS=darwin  GOARCH=arm64 go build -o bin/$(BINARY_NAME)-darwin-arm64 $(MAIN_PATH)
	GOOS=windows GOARCH=amd64 go build -o bin/$(BINARY_NAME)-windows-amd64.exe $(MAIN_PATH)
