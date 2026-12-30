# List the recipes.
default:
    @just --list

# Download the module's dependencies.
install:
    go mod download

# Compile every package, the examples too.
build:
    go build ./...

# Run the tests with the race detector.
test:
    go test -race -cover ./...

# Check the format and run go vet.
lint:
    @test -z "$(gofmt -s -l .)" || { echo "gofmt needs to run on:"; gofmt -s -l .; exit 1; }
    go vet ./...

# Apply gofmt.
format:
    gofmt -s -w .

# Everything CI runs: run before calling work done.
check: lint build test

# Run an example of examples/.
example name="basic_usage":
    go run ./examples/{{ name }}
