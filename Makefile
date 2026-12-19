BINARY := openet$(shell go env GOEXE)
COMMAND := ./cmd/openet

.DEFAULT_GOAL := help
.PHONY: help build doctor demo run format vet test check clean

help:
	@echo "make build    build $(BINARY)"
	@echo "make doctor   check the local executables Openet depends on"
	@echo "make demo     open the dashboard with simulated data"
	@echo "make run      open the dashboard on the current repository"
	@echo "make format   rewrite Go files with gofmt"
	@echo "make vet      vet for this platform and for Linux"
	@echo "make test     run every test"
	@echo "make check    format check, vet, test and build"
	@echo "make clean    remove $(BINARY)"

build:
	go build -trimpath -o $(BINARY) $(COMMAND)

doctor: build
	./$(BINARY) --doctor

demo: build
	./$(BINARY) --demo

run: build
	./$(BINARY)

format:
	gofmt -w .

vet:
	go vet ./...
	GOOS=linux go vet ./...

test:
	go test -count=1 ./...

check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "run make format"; exit 1; }
	$(MAKE) vet
	$(MAKE) test
	$(MAKE) build

clean:
	rm -f $(BINARY)
