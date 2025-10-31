# 快速开始

这是一个简单的示例，演示如何使用 `go-lipo` 创建 macOS 通用二进制文件。

## 前置条件

- Go 1.21 或更高版本
- 两个单架构的 Mach-O 可执行文件

## 步骤

### 1. 克隆仓库

```bash
git clone https://github.com/puppywang/go-lipo.git
cd go-lipo
```

### 2. 构建工具

```bash
go build -o lipo main.go
```

或使用 Makefile：

```bash
make build
```

### 3. 准备测试文件

假设你有两个单架构的可执行文件：
- `myapp.x64` (x86_64 架构)
- `myapp.arm64` (ARM64 架构)

### 4. 创建通用二进制

```bash
./lipo myapp.x64 myapp.arm64 -o myapp.universal
```

### 5. 验证结果

使用 macOS 的 `file` 命令：

```bash
file myapp.universal
```

预期输出：
```
myapp.universal: Mach-O universal binary with 2 architectures: [x86_64:Mach-O 64-bit executable x86_64] [arm64:Mach-O 64-bit executable arm64]
```

使用 `lipo -info` 命令：

```bash
lipo -info myapp.universal
```

预期输出：
```
Architectures in the fat file: myapp.universal are: x86_64 arm64
```

### 6. 测试执行

```bash
chmod +x myapp.universal
./myapp.universal
```

## 常见问题

**Q: 如果我只有一个架构的文件怎么办？**

A: 你需要先为另一个架构构建可执行文件。例如：

```bash
# 构建 x86_64
GOARCH=amd64 go build -o myapp.x64 main.go

# 构建 ARM64
GOARCH=arm64 go build -o myapp.arm64 main.go

# 合并
./lipo myapp.x64 myapp.arm64 -o myapp.universal
```

**Q: 支持哪些架构？**

A: 理论上支持所有 Mach-O 格式支持的架构，最常用的是：
- `x86_64` (Intel Mac)
- `arm64` (Apple Silicon)

**Q: 可以合并两个以上的架构吗？**

A: 可以！只需添加更多输入文件：

```bash
./lipo file1 file2 file3 -o output
```

## 下一步

查看完整的 [README.md](README.md) 了解更多详细信息和高级用法。
