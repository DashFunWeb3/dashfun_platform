# Makefile 位于 api 目录下

PROTO_SRC_DIR := ./proto
PROTO_OUT_DIR := ./gen # 输出目录，可自定义
PROTO_FILES := $(shell find $(PROTO_SRC_DIR) -name "*.proto")

.PHONY: all

all: generate

generate:
	@echo "Compiling all .proto files..."
	@mkdir -p $(PROTO_OUT_DIR)
	@protoc \
		--proto_path=$(PROTO_SRC_DIR) \
		--go_out=$(PROTO_OUT_DIR) \
		--go_opt=paths=source_relative \
		--go-grpc_out=$(PROTO_OUT_DIR) \
		--go-grpc_opt=paths=source_relative \
		$(PROTO_FILES)
	@echo "Done."
