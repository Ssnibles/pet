.PHONY: \
	dep \
	install \
	build \
	vet \
	lint \
	fmt \
	test \
	check \
	completions \
	smoke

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

# completions regenerates the zsh completion that releases install.
completions: build
	./pet completion zsh > misc/completions/zsh/_pet

# smoke runs the CLI end to end with a stand-in for fzf.
smoke: build
	./scripts/smoke.sh ./pet
