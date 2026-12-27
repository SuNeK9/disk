# Contributing

Thanks for your interest in contributing to `disk`! Bug reports, documentation improvements, tests, and code contributions are all welcome.

## Find something to work on

Look for issues labeled [`good first issue`](https://github.com/shootercheng/disk/labels/good%20first%20issue). If you have a larger change in mind, open an issue first so we can agree on the approach. If an issue is unclear, ask a question on it before starting.

## Set up and verify your changes

- Install Go 1.25.5 or a compatible newer version.
- Run the full test suite with `go test ./...` (or `make test`).
- Build both command-line tools with `make build`.
- Format changed Go files with `gofmt`.

Tests should be self-contained and must not depend on an AI API key or delete files outside their temporary test directories.

## Open a pull request

- Keep each change focused and link the related issue when there is one.
- Add or update tests for behavior changes, and update the README or other documentation when user-facing behavior changes.
- In the PR description, explain the problem, the approach, and which tests or build commands you ran.
- Discuss new dependencies in an issue before adding them; the project currently uses only the Go standard library.

## 贡献指南

感谢你考虑为 `disk` 做贡献！欢迎提交问题反馈、文档改进、测试和代码。

### 选择任务

可以从带有 [`good first issue`](https://github.com/shootercheng/disk/labels/good%20first%20issue) 标签的 issue 开始。对于较大的功能或行为变更，请先创建 issue 讨论方案；如果 issue 描述不清楚，开始开发前可以先在 issue 下提问。

### 配置环境并验证改动

- 安装 Go 1.25.5 或兼容的更新版本。
- 使用 `go test ./...`（或 `make test`）运行全部测试。
- 使用 `make build` 编译两个命令行工具。
- 使用 `gofmt` 格式化修改过的 Go 文件。

测试应当可独立运行，不依赖 AI API 密钥，也不得删除临时测试目录以外的文件。

### 提交 Pull Request

- 保持每个改动聚焦；如果有相关 issue，请在 PR 中关联。
- 行为变更应新增或更新测试；用户可见的行为变化应同步更新 README 或其他文档。
- 在 PR 描述中说明问题、解决方案，以及运行过的测试或构建命令。
- 项目目前仅使用 Go 标准库；如需新增依赖，请先通过 issue 讨论。
