# OneTiny 构建系统

本文档定义 OneTiny 的长期构建契约。目标是让本地开发和 CI 使用同一套入口，避免构建规则散落在 `justfile`、`Taskfile.yml` 和 GitHub Actions 脚本里。

## 分层职责

构建系统分三层：

- `justfile`：本地体验层。只保留短命令、别名和开发者常用入口，不承载真实构建规则。
- `Taskfile.yml`：构建编排层。本地和 CI 的 canonical 入口，负责串联 check、build、package、dist 任务图。
- `tools/buildtool`：构建规则层。固化 target 解析、artifact 命名、输出路径、zip、checksum、版本校验和产物校验。

GitHub Actions 只负责准备平台环境、调用 `task`、上传产物或 release assets。`.github/workflows/ci.yml` 在 PR 和 main push 时运行 `task check`；`.github/workflows/release.yml` 在构建发布产物前也会先运行同一检查。不要在 workflow 里重复手写 `go build`、平台资源生成、压缩包命名或 checksum 规则。

## Target 和 Artifact

构建目标使用 `GOOS-GOARCH` 格式：

- `linux-amd64`
- `windows-amd64`
- `darwin-amd64`
- `darwin-arm64`

发布 artifact 使用面向用户的 label：

- `linux-amd64` -> `linux-x64`
- `windows-amd64` -> `windows-x64`
- `darwin-amd64` -> `darwin-x64`
- `darwin-arm64` -> `darwin-arm64`

CLI artifact 命名：

```text
onetiny-cli-<platform-label>.zip
```

GUI artifact 命名：

```text
onetiny-gui-<platform-label>.zip
```

本地开发不需要校验清单。分发时如需为 `dist/` 下已有的 ZIP 生成 SHA-256 清单，直接运行 `task dist:checksums`；这不会重新打包或发布应用。默认输出路径为：

```text
dist/onetiny-checksums.txt
```

## 常用命令

在仓库根目录执行 `just` 可查看五个日常开发入口：

| 命令 | 用途 |
| --- | --- |
| `just run-gui` | 直接运行当前源码的桌面界面，不需要先打包。 |
| `just run-cli --help` | 运行当前源码的 CLI；子命令和参数原样传递，例如 `just run-cli config --help`。 |
| `just check` | 静态检查、全量测试，并编译 CLI 和 GUI。 |
| `just package-gui` | 打当前平台的应用包。在 Mac 上可接着执行 `open "$PWD/build/bin/OneTiny.app"`。 |
| `just dist-gui` | 生成当前平台的 GUI 分发 ZIP。 |

原先的 `just gui` / `just cli` 是只编译、不启动的别名，现已移除。只需编译时直接用 `task build:gui` / `task build:cli`，产物位置见 `task dev:info`。安装钩子、提交前检查和推送前检查分别用 `task hooks:install`、`task check:precommit` 和 `task check:prepush`。

指定目标平台、版本或复现 CI 时，直接使用 `task`：

```bash
rtk task dev:info TARGET=windows-amd64
rtk task dist:cli TARGET=linux-amd64 VERSION=v0.6.1
rtk task dist:gui TARGET=windows-amd64 VERSION=v0.6.1
rtk task package:gui TARGET=darwin-arm64 VERSION=v0.6.1
```

## 当前平台边界

CLI 可以在 Linux runner 上交叉编译多个平台目标。

GUI 应在目标系统 runner 上构建：

- macOS `.app` 和 codesign 在 macOS runner 上执行。
- Windows GUI 和 `.syso` 在 Windows runner 上执行。
- Linux GUI/package 在 Linux runner 上执行。

`tools/buildtool` 可以集中规则，但不会改变底层平台限制。

## 扩展规则

新增构建规则时按以下顺序放置：

1. 影响 artifact 名称、target、路径、zip、checksum、版本或产物校验的规则，放进 `tools/buildtool` 并加 Go 测试。
2. 只负责串任务的流程，放进 `Taskfile.yml`。
3. 只为本地输入更短或更顺手的入口，放进 `justfile`。
4. CI workflow 只能增加环境准备、缓存、artifact 上传和 release 上传步骤。

Windows installer、Linux AppImage/deb/rpm、macOS notarization、签名和发布前校验都应优先扩展 `tools/buildtool`，再由 `Taskfile.yml` 调用。

## 生成物

这些是构建产物，不应作为源文件维护：

- `build/`
- `dist/`
- `cmd/gui/rsrc_windows_*.syso`

GUI 使用 Go 1.27.3+ 和 MyGo 原生控件，无前端构建步骤。macOS 打包用系统 `sips` 生成 `.icns` 并签名；Windows 资源由固定版本的 `go-winres` 从品牌 PNG、manifest 和版本描述生成。GUI 的 zip 名称、`.app` 结构、版本注入和更新渠道保持不变。
