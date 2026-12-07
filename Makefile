.PHONY: \
	dep \
	install \
	build \
	vet \
	lint \
	fmt \
	test \
	test-race \
	check \
	vuln \
	completions \
	smoke \
	demo \
	demo-list

# Untracked files are included so make fmt covers work in progress.
GOFILES := $(shell git ls-files --cached --others --exclude-standard '*.go')

dep:
	go mod download

build: main.go
	go build -o pet $<

install: main.go
	go install

test:
	go test ./...

# test-race needs cgo, which the plain test target does not.
test-race:
	go test -race ./...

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

# smoke runs the non-interactive CLI end to end.
smoke: build
	./scripts/smoke.sh ./pet

# vuln needs network access to download the vulnerability database.
vuln:
	govulncheck ./...

# demo runs pet against a throwaway config seeded with the demo snippets.
demo: build
	./scripts/demo.sh search

demo-list: build
	./scripts/demo.sh list
