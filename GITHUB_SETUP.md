# 提交到 GitHub 步骤指南

按照以下步骤将 go-lipo 项目提交到 GitHub。

## 步骤 1: 在 GitHub 上创建新仓库

1. 登录 [GitHub](https://github.com)
2. 点击右上角的 "+" 按钮，选择 "New repository"
3. 填写仓库信息：
   - **Repository name**: `go-lipo`
   - **Description**: `A simple Go implementation of the lipo tool for creating macOS universal binaries`
   - **Visibility**: Public 或 Private（根据你的需求）
   - **不要**勾选 "Initialize this repository with a README"（因为我们已经有了）
4. 点击 "Create repository"

## 步骤 2: 初始化本地 Git 仓库

在 `tools` 目录下执行：

```bash
# 初始化 Git 仓库
git init

# 添加所有文件
git add .

# 创建第一次提交
git commit -m "Initial commit: go-lipo tool"
```

## 步骤 3: 连接到 GitHub 仓库

将下面的 `puppywang` 替换为你的 GitHub 用户名：

```bash
# 添加远程仓库
git remote add origin https://github.com/puppywang/go-lipo.git

# 推送到 GitHub
git branch -M main
git push -u origin main
```

## 步骤 4: 更新 README 中的链接

在推送后，记得更新以下文件中的 `puppywang`：

1. `README.md` - 安装命令和链接
2. `CONTRIBUTING.md` - Issues 链接
3. `.goreleaser.yml` - release 配置
4. `QUICKSTART.md` - 克隆命令

搜索并替换所有 `puppywang` 为你的实际 GitHub 用户名。

## 步骤 5: 创建第一个 Release（可选）

```bash
# 创建并推送 tag
git tag -a v0.1.0 -m "First release"
git push origin v0.1.0
```

如果你配置了 GitHub Actions 和 GoReleaser，这将自动触发 release 构建。

## 步骤 6: 添加仓库描述和主题

在 GitHub 仓库页面：

1. 点击右侧的 ⚙️ (Settings 图标旁边的齿轮)
2. 添加描述
3. 添加主题标签：`go`, `golang`, `macos`, `lipo`, `universal-binary`, `fat-binary`, `build-tool`

## 步骤 7: 启用 GitHub Actions（可选）

如果你想使用 CI/CD：

1. 确保仓库中有 `.github/workflows/` 目录
2. 推送代码后，GitHub Actions 会自动运行
3. 在仓库的 "Actions" 标签页查看运行状态

## 目录结构

提交后的仓库结构应该是：

```
go-lipo/
├── .github/
│   └── workflows/
│       ├── ci.yml
│       └── release.yml
├── .gitignore
├── .goreleaser.yml
├── CONTRIBUTING.md
├── LICENSE
├── Makefile
├── README.md
├── QUICKSTART.md
├── go.mod
└── main.go
```

## Windows 用户注意事项

由于你在使用 Windows cmd，Git 命令稍有不同：

```cmd
REM 初始化
git init

REM 添加文件
git add .

REM 提交
git commit -m "Initial commit: go-lipo tool"

REM 添加远程仓库（替换 puppywang）
git remote add origin https://github.com/puppywang/go-lipo.git

REM 推送
git branch -M main
git push -u origin main
```

## 完成！

现在你的 go-lipo 工具已经在 GitHub 上了！🎉

别忘了：
- [ ] 更新所有文件中的 `puppywang`
- [ ] 添加仓库描述和主题
- [ ] 测试 `go install` 命令是否正常工作
- [ ] 分享你的项目！
