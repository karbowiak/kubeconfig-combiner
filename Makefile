BINARY_NAME=kubeconfig-combiner
INSTALL_PATH=$(HOME)/.local/bin

.PHONY: all build install test clean

all: build

build:
	go build -ldflags="-s -w" -o $(BINARY_NAME) main.go

install: build
	mkdir -p $(INSTALL_PATH)
	mv $(BINARY_NAME) $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "Installed to $(INSTALL_PATH)/$(BINARY_NAME)"

test:
	go test -v ./...

clean:
	rm -f $(BINARY_NAME)
