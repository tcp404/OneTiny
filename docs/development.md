# OneTiny 开发规范

本文档记录日常开发、代码组织、测试、生成物和发版规则。架构边界见 [architecture.md](architecture.md)。

## 基本约定

- 使用简体中文写项目内面向维护者的文档。
- Go module 路径统一使用 `github.com/tcp404/OneTiny`，不要恢复大小写混用或旧仓库路径。
- CLI 入口是 `./cmd/cli`，GUI 入口是 `./cmd/gui`。
- 项目不提供公共 Go SDK，因此不要新增 `pkg/`。
- 代码变更应尽量小步提交，PR 标题使用 Conventional Commits。
- 默认使用 squash merge，除非维护者明确要求保留 merge commit。

## 代码组织

优先把代码放在最接近使用方的位置：

- CLI-only：`cmd/cli/`
- GUI bootstrap-only：`cmd/gui/`
- MyGo 原生界面与桌面适配：`internal/gui/`
- GUI 和 CLI 共享的应用服务：`internal/app/`
- HTTP server 生命周期和路由：`internal/server/`
- HTTP handler：`internal/server/handler/`
- 文件共享领域逻辑：`internal/share/`
- 临时列表领域逻辑：`internal/scratch/`
- 配置读写：`internal/config/`
- 当前进程状态：`internal/runtime/`
- 密码和凭据：`internal/security/`
- 访问日志：`internal/accesslog/`
- 自动更新共享逻辑：`internal/updater/`

不要为了“看起来复用”提前抽包。只有当职责稳定、调用方真实存在、依赖方向清楚时，才新增内部包。

## 配置变更规范

配置变更必须遵守一个可信源：

- 读配置：`store.Load()`。
- 写普通配置：`store.Patch(config.ConfigPatch{...})`。
- 写安全配置：`store.PatchSecurity(config.SecurityPatch{...})`。
- 校验安全配置：`store.ValidateSecureConfigFor(...)`。

不要在其他包中直接操作 Viper 或 YAML 文件。

入口行为：

- CLI 主命令 flag 只覆盖内存中的 `runtime.Runtime`。
- `onetiny config` 只写配置文件。
- `onetiny sec` 只写安全配置。
- GUI 变更先落盘，再用保存后的配置派生新的运行态。

仅供桌面使用的最近共享目录 `gui.recent_roots` 是持久化偏好，不要映射进 runtime 或增加 CLI flag。测试覆盖启动与切换成功后记入、失败不记入、配置重载、去重及清除不停止服务。

新增影响运行态的配置字段时，同时更新：

- `internal/config.Config`
- `internal/config.ConfigPatch` 或 `internal/config.SecurityPatch`
- `configSettings`
- `configFromViper`
- `internal/runtime.PersistentConfig` 和 `runtime.Snapshot`
- CLI flag 或 GUI DTO，如果该字段对用户可见
- scratch 限制字段还需要更新 CLI root flag、`onetiny config`、GUI DTO 和原生设置表单。
- 对应测试
- [architecture.md](architecture.md) 的配置分类

## 运行态变更规范

运行态来自两部分：

- 持久化配置：CLI、GUI 启动和应用服务刷新都调用 `app.RuntimeConfig`，将已校验的 `config.Config` 转成 `runtime.PersistentConfig`。新增字段时只维护这一份映射。
- 进程信息：由 `runtime.NewProcess()` 创建。

不要把这些字段写进配置文件：

- `Output`
- `OS`
- `IP`
- `Pwd`
- `SessionVal`

如果一个字段只描述当前进程、当前窗口、当前 server 或当前请求，它应在 runtime、manager、service 或 request context 中，不应进 `config.Config`。

## HTTP 层规范

`internal/server` 的职责是运行 HTTP 服务，不是应用配置中心。

新增路由时：

- 路径常量放 `internal/server/routepath`。
- route 注册放 `internal/server/routes`。
- handler 放 `internal/server/handler/<domain>`。
- 需要访问当前配置时读取 `runtime.Snapshot`。
- handler 仅用 `middleware.Report` 标记业务事件与结果；不要自行取 IP、拼接请求 URL、猜响应状态或写日志。请求记录与业务事件用服务端分配的请求 ID 关联。HTTP 状态不代表业务动作成功。
- 不在 handler 中写配置文件。

middleware 只做横切逻辑，例如 session、登录检查、访问日志、运行态注入。

## 桌面 GUI 规范

`internal/gui` 使用 MyGo 原生控件；`cmd/gui` 仅负责装配。配置、共享、日志和更新操作继续通过 `internal/app.Service`，窗口代码不读写配置文件。界面状态只在主线程修改；阻塞操作放入后台，结果通过 `Window.Update` 回到主线程。使用 `ui.NewTester` 验证按钮、表单、确认与取消，不需要显示器或浏览器。

## 生成物和构建产物

GUI 没有 TypeScript 绑定或嵌入的桌面网页。提交源图标、打包资源描述和 manifest，不提交 `build/`、`dist/` 或 `cmd/gui/rsrc_windows_*.syso`。

## 品牌资源规范

品牌资源采用一源多产物：

- 源文件：`resource/logo/logo.png` 和 `resource/logo/favicon.ico`。
- HTTP 页面：`/logo.png` 和 `/favicon.ico` 从 `resource/logo/` 嵌入资源读取。
- 桌面窗口、Dock 和托盘直接读取 `resource.FS` 内的同一张 PNG，无需维护副本。
- 平台图标在打包时从品牌 PNG 生成；更新后运行相应的 `task package:gui` 验证。

`README/logo.svg` 仅作为 README 展示素材，不参与运行时或发布构建。

## 测试规范

日常 Go 变更至少跑：

```bash
rtk go test ./...
```

影响入口、依赖注入、配置或 server 生命周期时，额外跑：

```bash
rtk go build ./cmd/cli ./cmd/gui
rtk proxy git diff --check
```

影响桌面交互时，运行 `rtk go test ./internal/gui`，并在目标系统手测托盘、文件选择器、关闭隐藏和退出确认。

测试应该优先验证行为，不验证实现细节。配置和运行态相关测试应覆盖：

- 默认配置创建。
- patch 后重新 load。
- CLI flag 不落盘。
- GUI patch 先落盘再刷新运行态。
- 安全配置缺失时不能开启登录保护。

## PR 规范

PR 说明使用 `.github/PULL_REQUEST_TEMPLATE.md`。不要删掉模板里的核心小节，确实不适用时在对应位置说明原因。

PR 应包含：

- Summary：说明用户可见变化或架构边界变化。
- Architecture / Config Impact：说明是否影响目录职责、依赖方向、配置可信源或运行态。
- Test Plan：列出实际执行过的命令。
- 如果移动目录或改 import path，说明旧路径为什么不能保留。
- 如果改配置字段，说明持久化/运行态分类。
- 如果修改生成物，说明来源命令。

默认合并方式是 squash merge。

合并前确认 CI 的 `task check` 已通过；`.github/workflows/ci.yml` 会在 PR 和 main push 上运行。

PR checklist 中关于 `internal/config.Store`、运行态字段、旧目录和 release-please 的条目是架构守门项。勾选前应看实际 diff，不要把 checklist 当成形式化文本。

## 发版规范

OneTiny 使用 release-please。

正常发版流程：

1. release-please 自动创建 release PR。
2. 确认版本号和 changelog。
3. 合并 release PR。
4. 等 Release Please workflow 和 release build workflow（其中先运行一次 `task check`）完成。
5. 如果 release 被创建为 draft，确认附件齐全后发布 draft。

不要手动创建 tag 或 `gh release create`。如果 release-please 的版本号不符合项目阶段，应先调整 release-please 配置，再让机器人重新生成 release PR。

当前项目仍处于 `0.x` 阶段。breaking change 默认应升 minor，而不是进入 `1.0.0`。这个规则由 `release-please-config.json` 中的 `bump-minor-pre-major` 保持。
