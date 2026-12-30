APP := mini-paste
APP_NAME := Mini Paste
GO ?= go
BUILD_DIR := build
PLATFORM ?= darwin/arm64
PLATFORMS ?= darwin/arm64,darwin/amd64,linux/amd64,linux/arm64,windows/amd64,windows/arm64
BUNDLE_DIR := $(BUILD_DIR)/$(subst /,-,$(PLATFORM))

.PHONY: all build app app-all run test fix vet lint check fmt clean install

all: build

## 编译当前平台命令行可执行文件（可用 GOOS/GOARCH 交叉编译）
build:
	$(GO) build -o $(APP)$(if $(filter windows,$(GOOS)),.exe,) .

## 使用 MyGo 构建应用，默认 macOS arm64；可指定 PLATFORM=darwin/amd64 或 linux/amd64 等
app:
	$(GO) tool mygo build -platform $(PLATFORM) -skip-dmg -skip-installer

## 一次构建全部桌面平台产物（macOS arm64/amd64 分别构建、Linux amd64/arm64、Windows amd64/arm64）
app-all:
	$(GO) tool mygo build -platform $(PLATFORMS)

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
	rm -f $(APP) $(APP).exe
	rm -rf $(BUILD_DIR) dist .mygo

install: app
	-pkill -f '[M]ini Paste'
	-rm -r "/Applications/$(APP_NAME).app"
	mv "$(BUNDLE_DIR)/$(APP_NAME).app" /Applications
	open -a /Applications/$(APP_NAME).app

tag:
# 删除Tag
# 	git tag -d v0.1.0
# 	git push origin --delete v0.1.0
# 创建推送Tag
	git tag v0.1.0
	git push origin v0.1.0
