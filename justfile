set dotenv-load := true
set shell := ["bash", "-euo", "pipefail", "-c"]

[default]
[private]
[doc("列出本地开发命令")]
help:
    @just --list

[doc("从当前源码启动桌面界面")]
run-gui:
    go run ./cmd/gui

[doc("从当前源码运行 CLI，原样传递子命令和参数")]
[positional-arguments]
run-cli *args:
    go run ./cmd/cli "$@"

[doc("运行静态检查、全量测试并编译 CLI 和 GUI")]
check:
    task check

[doc("生成当前平台的桌面应用；macOS 产物为 build/bin/OneTiny.app")]
package-gui:
    task package:gui

[doc("生成当前平台的 GUI 分发 ZIP")]
dist-gui:
    task dist:gui
