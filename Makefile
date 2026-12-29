APP := mini-clipboard-go
GO ?= go
BUILD_DIR := build

.PHONY: all build app run test fix vet lint check fmt clean

all: build

## 编译命令行可执行文件
build:
	$(GO) build -o $(APP) .

## 使用 MyGo 打包 macOS 应用与 DMG
app:
	$(GO) tool mygo build

run:
	$(GO) run .

test:
	$(GO) test ./...

fmt:
	$(GO) fmt ./...

fix:
	$(GO) fix ./...

vet:
	$(GO) vet ./...

lint: vet
	@if command -v staticcheck >/dev/null 2>&1; then staticcheck ./...; else echo "staticcheck 未安装，已跳过"; fi

check: test lint

clean:
	rm -f $(APP)
	rm -rf $(BUILD_DIR) dist .mygo

install: app
	-rm -r /Applications/Mini\ Clipboard\ Go.app
	mv ./build/darwin-arm64/Mini\ Clipboard\ Go.app /Applications