# 贡献指南

感谢你对 go-lipo 项目的关注！我们欢迎各种形式的贡献。

## 如何贡献

### 报告 Bug

如果你发现了 bug，请：

1. 检查 [Issues](https://github.com/puppywang/go-lipo/issues) 确保问题还未被报告
2. 创建新的 Issue，包含：
   - 清晰的标题和描述
   - 重现步骤
   - 预期行为和实际行为
   - 你的环境信息（操作系统、Go 版本等）
   - 相关的日志或错误信息

### 提出新功能

如果你有新功能的想法：

1. 先创建一个 Issue 讨论该功能
2. 等待维护者的反馈
3. 如果被批准，可以开始实现

### 提交代码

1. **Fork 仓库**

2. **创建分支**
   ```bash
   git checkout -b feature/your-feature-name
   ```

3. **编写代码**
   - 遵循 Go 代码规范
   - 添加必要的注释
   - 确保代码通过 `go fmt` 和 `go vet`

4. **测试**
   ```bash
   go test ./...
   go vet ./...
   ```

5. **提交更改**
   ```bash
   git add .
   git commit -m "feat: 添加新功能的简短描述"
   ```

6. **推送到 GitHub**
   ```bash
   git push origin feature/your-feature-name
   ```

7. **创建 Pull Request**
   - 提供清晰的标题和描述
   - 引用相关的 Issue
   - 等待代码审查

## 代码规范

- 遵循 [Effective Go](https://golang.org/doc/effective_go.html)
- 使用 `go fmt` 格式化代码
- 使用有意义的变量和函数名
- 添加必要的注释，特别是导出的函数和类型
- 保持函数简短和专注

## Commit 信息规范

我们推荐使用 [Conventional Commits](https://www.conventionalcommits.org/) 格式：

- `feat:` 新功能
- `fix:` 修复 bug
- `docs:` 文档更新
- `style:` 代码格式（不影响代码运行）
- `refactor:` 重构
- `test:` 测试相关
- `chore:` 构建过程或辅助工具的变动

示例：
```
feat: 添加对 32 位架构的支持
fix: 修复文件对齐计算错误
docs: 更新 README 安装说明
```

## 问题？

如有任何问题，欢迎在 Issue 中提问或联系维护者。

再次感谢你的贡献！🎉
