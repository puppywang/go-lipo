.PHONY: build clean install test

# 默认目标
all: build

# 构建二进制文件
build:
	go build -o lipo main.go

# 构建并安装到 $GOPATH/bin
install:
	go install

# 清理构建产物
clean:
	rm -f lipo
	rm -f *.x64 *.arm64 *.universal *.osx
	go clean

# 运行测试
test:
	go test -v ./...

# 格式化代码
fmt:
	go fmt ./...

# 代码检查
vet:
	go vet ./...

# 交叉编译多个平台
build-all:
	GOOS=darwin GOARCH=amd64 go build -o dist/lipo-darwin-amd64 main.go
	GOOS=darwin GOARCH=arm64 go build -o dist/lipo-darwin-arm64 main.go
	GOOS=linux GOARCH=amd64 go build -o dist/lipo-linux-amd64 main.go
	GOOS=linux GOARCH=arm64 go build -o dist/lipo-linux-arm64 main.go
	GOOS=windows GOARCH=amd64 go build -o dist/lipo-windows-amd64.exe main.go

# 显示帮助信息
help:
	@echo "可用的 make 目标:"
	@echo "  build      - 构建二进制文件"
	@echo "  install    - 安装到 \$$GOPATH/bin"
	@echo "  clean      - 清理构建产物"
	@echo "  test       - 运行测试"
	@echo "  fmt        - 格式化代码"
	@echo "  vet        - 代码检查"
	@echo "  build-all  - 交叉编译多个平台"
	@echo "  help       - 显示此帮助信息"
