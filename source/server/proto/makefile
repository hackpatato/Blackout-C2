
.ONESHELL:
GOBIN := $(shell go env GOPATH)/bin
export PATH := $(PATH):$(GOBIN)

.PHONY: build_proto first

build_proto:
	mkdir -p ./protoTransport
	protoc --go_out=./protoTransport --go_opt=paths=source_relative \
		--go-grpc_out=./protoTransport --go-grpc_opt=paths=source_relative \
		service.proto

first:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	which protoc-gen-go protoc-gen-go-grpc