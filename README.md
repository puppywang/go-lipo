# go-lipo

A simple Go implementation of the `lipo` tool for creating macOS universal (fat) binaries.

## 简介

`go-lipo` 是一个用 Go 语言编写的轻量级工具，用于将多个单架构的 Mach-O 可执行文件合并成一个通用二进制文件（Universal Binary / Fat Binary）。这对于需要在不同 macOS 架构（如 x86_64 和 ARM64）上运行的应用程序非常有用。

## 特性

- ✅ 支持合并多个 Mach-O 架构文件
- ✅ 自动从源文件读取正确的 CPU 类型和子类型
- ✅ 16KB 字节对齐以确保最佳性能
- ✅ 简单易用的命令行接口
- ✅ 纯 Go 实现，无需外部依赖

## 安装

### 方式 1: 使用 go install

```bash
go install github.com/puppywang/go-lipo@latest
```

### 方式 2: 从源码构建

```bash
git clone https://github.com/puppywang/go-lipo.git
cd go-lipo
go build -o lipo
```

## 使用方法

### 基本用法

```bash
go-lipo <input_file_1> <input_file_2> ... -o <output_file>
```

### 示例

合并 x86_64 和 ARM64 架构的二进制文件：

```bash
# 使用编译后的二进制
lipo myapp.x64 myapp.arm64 -o myapp.universal

# 或使用 go run
go run . myapp.x64 myapp.arm64 -o myapp.universal
```

### 验证生成的文件

使用 macOS 的 `file` 命令验证生成的通用二进制：

```bash
file myapp.universal
```

输出示例：
```
myapp.universal: Mach-O universal binary with 2 architectures: [x86_64:Mach-O 64-bit executable x86_64] [arm64:Mach-O 64-bit executable arm64]
```

使用 `lipo` 命令查看详细信息：

```bash
lipo -info myapp.universal
```

## 工作原理

1. **读取源文件**：从每个输入的 Mach-O 文件中读取 CPU 类型和子类型
2. **计算布局**：计算每个架构在输出文件中的偏移量和对齐填充
3. **写入头部**：写入 Fat Binary 头部和每个架构的头部信息
4. **写入数据**：按顺序写入填充和实际的二进制数据

## 技术细节

- **对齐方式**：使用 16KB（2^14 字节）对齐，这是 macOS 推荐的对齐方式
- **字节序**：Fat Binary 头部使用大端字节序（Big Endian）
- **格式**：符合 Apple 的 Mach-O Fat Binary 格式规范

## 限制

- 仅支持 Mach-O 格式的文件（macOS 可执行文件）
- 至少需要两个输入文件
- 不支持嵌套的 Fat Binary（输入文件必须是单架构）

## 常见架构

- `x86_64` / `amd64`: Intel 64-bit
- `arm64`: Apple Silicon (M1/M2/M3)

## 开发

### 运行测试

```bash
go test ./...
```

### 构建

```bash
# 本地构建
go build -o lipo

# 交叉编译
GOOS=darwin GOARCH=amd64 go build -o lipo.amd64
GOOS=darwin GOARCH=arm64 go build -o lipo.arm64
```

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

## 贡献

欢迎提交 Issue 和 Pull Request！

## 相关链接

- [Mach-O File Format](https://developer.apple.com/documentation/kernel/mach-o)
- [Apple's lipo tool](https://ss64.com/osx/lipo.html)

## 作者

Created with ❤️ for the Go community
