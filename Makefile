APP_NAME := TheBabelTower
DIST_DIR := dist
CMD_PKG := ./cmd/babeltower

.PHONY: all test test-model vet build-windows build-linux clean

all: test build-windows

test:
	go test -v -race ./...

test-model:
	go test -v -race ./internal/model/...

vet:
	go vet ./...

build-windows:
	@mkdir -p $(DIST_DIR)
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o $(DIST_DIR)/$(APP_NAME).exe $(CMD_PKG)
	@file $(DIST_DIR)/$(APP_NAME).exe
	@ls -lh $(DIST_DIR)/$(APP_NAME).exe

build-linux:
	@mkdir -p $(DIST_DIR)
	GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/$(APP_NAME) $(CMD_PKG)
	@ls -lh $(DIST_DIR)/$(APP_NAME)

clean:
	rm -rf $(DIST_DIR)
