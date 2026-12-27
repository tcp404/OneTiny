<p align="center"><img src="resource/logo/logo.png" width="80" height="80" alt="OneTiny 标志"></p>

# OneTiny

**选一个文件夹，发一个局域网地址。对方用浏览器就能拿文件。**

把相机里的原图分给桌边的朋友，或者把 Linux 机器上刚编好的程序拿到 Windows 上试一试：只要两台设备在同一个能互访的局域网里，就不用先把文件传到网盘。OneTiny 跑在放文件的那台电脑上；接收的人不用装客户端，也不用注册云账号。

**[下载 OneTiny](https://github.com/tcp404/OneTiny/releases/latest)** · [第一次共享](#第一次共享) · [命令行用法](#命令行用法) · [从源码运行](#从源码运行)

[![License: MITNC-1.1](https://img.shields.io/badge/License-MITNC--1.1-red.svg)](LICENSE)

## 第一次共享

1. **在放文件的电脑上**，从[发布页](https://github.com/tcp404/OneTiny/releases/latest)下载对应系统的 `onetiny-gui-…zip`，解压后打开 OneTiny。打开面板本身不会开始共享。
2. 点 **更换目录 → 选择其他文件夹**，选好后点 **启动共享 → 复制地址**。下次可在同一个弹窗直接点最近共享过的目录。桌面端只在本机记住最近 5 个；移除记录不会删除文件。
3. **在另一台电脑或手机上**，用浏览器打开刚复制的地址，例如 `http://192.168.1.23:8192`。点文件旁的 **下载** 即可。传完后，在面板点 **停止共享**。

下载包怎么选？`gui` 是桌面面板，`cli` 是命令行版。Apple 芯片的 Mac 选 `darwin-arm64`，Intel Mac 选 `darwin-x64`；常见 64 位 Windows 和 Linux 电脑分别选 `windows-x64` 和 `linux-x64`。各版本提供哪些包，以发布页附件为准。

## 不只是下载文件

| 你想做什么 | 在 OneTiny 里怎么做 |
| --- | --- |
| 把一组照片发给几个人 | 每个人打开同一地址，各自挑文件；也可以把列表中的子文件夹打包成 ZIP 下载。 |
| 把手机拍的照片传回电脑 | 在面板开启 **允许上传**，再用手机浏览器打开共享页上传。文件会出现在当前共享目录里，不用数据线。 |
| 把一段命令或一张截图送到另一台机器 | 打开网页里的 **临时列表**，粘贴文本或选择图片。另一台设备可以复制原文或下载图片，不必为一段文字新建文件。 |
| 只让知道密码的人访问 | 在面板的 **安全** 页设置账号并开启 **登录保护**。访问日志默认显示最近 100 条匹配记录，可翻页或导出全部匹配的 CSV。当前文件位置见「关于」；每卷 10 MiB，最多保留当前卷和 4 个历史卷，不按天删除。「清空日志」包含所有历史分卷。 |

临时列表和共享文件夹是两回事：列表内容保存在内存中，退出 OneTiny 后不会保留；上传到文件夹的文件则保存在磁盘上。

**普通文件支持断点下载。** 下载中断后，可用支持续传的浏览器或下载工具继续；目录是临时打包的 ZIP，不保证续传。

## 命令行用法

如果你已经开着终端，或者放文件的是一台没有桌面的 Linux 机器，只需下载 `onetiny-cli-…zip`。下面的例子假设压缩包已解压，且当前目录下有一个准备分享的 `share` 文件夹。

```bash
# macOS / Linux：只共享 ./share，不接受向文件夹上传
./onetiny-cli -r ./share --allow=false
```

```powershell
# Windows PowerShell：同一件事
.\onetiny-cli.exe -r .\share --allow=false
```

打开终端打印的 `http://…` 地址即可访问；按 `Ctrl+C` 停止。需要临时换端口时，在启动命令后加 `-p 9000`。想让这个端口下次也生效，则运行 `./onetiny-cli config -p 9000`：`config` 只保存设置，不启动服务。其余参数见 `./onetiny-cli --help`。

**网页上传中断时**，恢复连接后再点「上传」即可；刷新了页面，就在同一浏览器、同一地址和目录重新选中原文件。页面会核对文件内容，再从服务端已确认的位置继续。会话在服务停止或闲置 24 小时后失效；续传不会覆盖同名文件。目标磁盘不支持续传时，可手动改用「普通上传」，它会从头上传，并可能覆盖同名文件。

## 共享前，记住两件事

- **只选打算给别人看的文件夹。** 初始配置不开启登录保护，也不允许向共享目录上传。OneTiny 使用 HTTP；登录保护限制谁能访问，不会加密传输。请在可信局域网中使用，不要把端口直接暴露到公网。
- **手机打不开？** 先确认它没有在用移动数据，再核对浏览器里填的是面板显示的局域网地址，而不是 `localhost`。如果连着访客 Wi-Fi，设备间可能被隔离；电脑防火墙也需要允许 OneTiny 接收入站连接。

## 从源码运行

源码版桌面面板使用 [MyGo](https://github.com/egoist/mygo) 原生 Go 控件，无需 Node.js 或 WebView。安装 Go 1.27.3 或更高版本，在仓库根目录运行：

```bash
go run ./cmd/gui
```

需要构建分发包时再安装 [Task](https://taskfile.dev/)，运行 `task dist:gui` 或 `task dist:cli`。更多细节见[构建说明](docs/build.md)、[架构说明](docs/architecture.md)和[开发指南](docs/development.md)。

## 许可证

本项目以 [MITNC-1.1](LICENSE) 发布：[MIT + No Capture License](https://github.com/the-shop/mitnc)。它保留 MIT 式的使用、修改、分发与商用权利，但将协议定义的 Excluded Party 排除在外；这是 source-available 许可，不是 OSI 开源许可。

仓库内第三方资源（如 `resource/upload/` 下的脚本）继续遵循各自原有的许可证，例如 [resource/upload/LICENSE.txt](resource/upload/LICENSE.txt)。
