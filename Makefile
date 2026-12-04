.PHONY: \
	dep \
	install \
	build \
	vet \
	lint \
	fmt \
	test \
	check

GOFILES := $(shell git ls-files '*.go')

dep:
	go mod download

build: main.go
	go build -o pet $<

install: main.go
	go install

test:
	go test ./...

vet:
	go vet ./...

lint:
	golangci-lint run

fmt:
	gofmt -l -w $(GOFILES)
	golangci-lint fmt

# check runs everything CI runs.
check: vet lint test
