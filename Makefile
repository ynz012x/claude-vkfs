BIN_DIR := bin
BINARY  := $(BIN_DIR)/claude-vkfs
CMD     := ./cmd/claude-vkfs

.PHONY: build clean

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BINARY) $(CMD)

clean:
	rm -rf $(BIN_DIR)
