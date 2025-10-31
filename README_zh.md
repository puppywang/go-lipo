# go-lipo

一个用 Go 语言实现的简单 `lipo` 工具，用于创建 macOS 通用二进制文件（Universal Binary / Fat Binary）。

[English](README.md) | 简体中文

## 简介

`go-lipo` 是一个轻量级的命令行工具，可以将多个单架构的 Mach-O 可执行文件合并成一个通用二进制文件。这对于需要在不同 macOS 架构（如 Intel x86_64 和 Apple Silicon ARM64）上运行的应用程序非常有用。

## 特性

- ✅ 支持合并多个 Mach-O 架构文件
- ✅ 自动从源文件读取正确的 CPU 类型和子类型
- ✅ 16KB 字节对齐以确保最佳性能
- ✅ 简单易用的命令行接口
- ✅ 纯 Go 实现，无需外部依赖
- ✅ 跨平台支持（可在 Linux/Windows 上构建 macOS 二进制文件）

## 安装

### 方式 1: 使用 go install

```bash
go install github.com/puppywang/go-lipo@latest
```

### 方式 2: 从源码构建

```bash
git clone https://github.com/puppywang/go-lipo.git
cd go-lipo
go build -o lipo main.go
```

### 方式 3: 下载预编译二进制

从 [Releases](https://github.com/puppywang/go-lipo/releases) 页面下载适合你系统的二进制文件。

## 使用方法

### 基本语法

```bash
lipo <输入文件1> <输入文件2> ... -o <输出文件>
```

### 示例

#### 示例 1: 合并 Intel 和 Apple Silicon 二进制

```bash
lipo myapp.x64 myapp.arm64 -o myapp.universal
```

#### 示例 2: 使用 go run

```bash
go run main.go myapp.x64 myapp.arm64 -o myapp.universal
```

#### 示例 3: 合并多个架构

```bash
lipo app1 app2 app3 -o app.universal
```

### 验证生成的文件

使用 macOS 的 `file` 命令：

```bash
file myapp.universal
```

输出示例：
```
myapp.universal: Mach-O universal binary with 2 architectures: [x86_64:Mach-O 64-bit executable x86_64] [arm64:Mach-O 64-bit executable arm64]
```

使用 macOS 自带的 `lipo` 命令查看详细信息：

```bash
lipo -info myapp.universal
```

输出示例：
```
Architectures in the fat file: myapp.universal are: x86_64 arm64
```

## 实际应用场景

### 场景 1: Go 程序交叉编译

```bash
# 编译 x86_64 版本
GOOS=darwin GOARCH=amd64 go build -o myapp.x64 main.go

# 编译 ARM64 版本
GOOS=darwin GOARCH=arm64 go build -o myapp.arm64 main.go

# 合并成通用二进制
lipo myapp.x64 myapp.arm64 -o myapp

# 清理临时文件
rm myapp.x64 myapp.arm64
```

### 场景 2: 在 Linux/Windows 上构建 macOS 通用二进制

即使你不在 macOS 系统上，也可以使用 `go-lipo` 创建通用二进制：

```bash
# 在 Linux 或 Windows 上
GOOS=darwin GOARCH=amd64 go build -o app.x64
GOOS=darwin GOARCH=arm64 go build -o app.arm64

# 使用 go-lipo 合并
./lipo app.x64 app.arm64 -o app.universal
```

## 工作原理

1. **读取源文件**：从每个输入的 Mach-O 文件中读取 CPU 类型（cputype）和子类型（cpusubtype）
2. **计算布局**：计算每个架构在输出文件中的偏移量和对齐填充
3. **写入头部**：写入 Fat Binary 头部（magic number 和架构数量）以及每个架构的头部信息
4. **写入数据**：按顺序写入填充字节和实际的二进制数据

## 技术细节

- **对齐方式**：使用 16KB（2^14 = 16384 字节）对齐，这是 macOS 推荐的对齐方式
- **字节序**：Fat Binary 头部使用大端字节序（Big Endian）
- **格式**：完全符合 Apple 的 Mach-O Fat Binary 格式规范

## 架构支持

常见的 macOS 架构：

| 架构名称 | 说明 | CPU Type |
|---------|------|----------|
| `x86_64` / `amd64` | Intel 64-bit | 0x01000007 |
| `arm64` | Apple Silicon (M1/M2/M3/M4) | 0x0100000C |

## 限制

- ⚠️ 仅支持 Mach-O 格式的文件（macOS 可执行文件）
- ⚠️ 至少需要两个输入文件
- ⚠️ 输入文件必须是单架构（不支持嵌套的 Fat Binary）
- ⚠️ 文件大小受 uint32 限制（最大约 4GB）

## 常见问题

**Q: 为什么需要这个工具？macOS 不是自带 lipo 命令吗？**

A: 是的，但是：
- macOS 自带的 `lipo` 只能在 macOS 上运行
- `go-lipo` 可以在任何平台（Linux、Windows、macOS）上运行
- 适合 CI/CD 环境中的跨平台构建
- 代码简单，易于理解和修改

**Q: 可以用它处理非 Go 程序吗？**

A: 可以！只要是 Mach-O 格式的可执行文件都可以，包括：
- C/C++ 编译的程序
- Rust 编译的程序
- Swift 编译的程序
- 任何其他生成 Mach-O 格式的编译器

**Q: 生成的文件能在 macOS 上正常运行吗？**

A: 是的，生成的文件完全符合 Apple 的 Mach-O Fat Binary 规范，可以在 macOS 上正常运行。

## 开发

### 本地开发

```bash
# 克隆仓库
git clone https://github.com/puppywang/go-lipo.git
cd go-lipo

# 构建
make build

# 运行测试
make test

# 代码格式化
make fmt

# 代码检查
make vet
```

### 项目结构

```
go-lipo/
├── main.go              # 主程序
├── go.mod              # Go 模块文件
├── README.md           # 英文文档
├── README_zh.md        # 中文文档
├── LICENSE             # MIT 许可证
├── Makefile            # 构建脚本
└── .github/
    └── workflows/      # GitHub Actions
```

## 贡献

欢迎贡献！请查看 [CONTRIBUTING.md](CONTRIBUTING.md) 了解如何参与项目。

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

## 相关资源

- [Mach-O File Format Reference](https://developer.apple.com/documentation/kernel/mach-o)
- [Apple's lipo Documentation](https://ss64.com/osx/lipo.html)
- [Universal Binary](https://en.wikipedia.org/wiki/Universal_binary)

## 致谢

感谢所有贡献者和使用者！

---

**如果这个项目对你有帮助，请给个 ⭐️！**
