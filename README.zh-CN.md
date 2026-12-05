# imgplug

一个命令行，调用所有图像、视频和语音 API。命令和参数对每家厂商都一样；每家厂商是一个 provider 插件，也就是一个 TOML 文件，负责把命令适配到它的 API。

```sh
imgplug provider add vibetoken           # install a provider plugin
imgplug provider login vibetoken         # save its API key
imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 1:1 -o out/

# same flags, another vendor
imgplug image -m grsai:nano-banana-2.1 "a red apple" --aspect 1:1 -o out/
```

[English](README.md) · [网站](https://vt-cli.lutaonan.com)

## 安装

### macOS 和 Linux

```sh
curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash
```

它会把 `imgplug` 安装到 `~/.local/bin`。再运行一次即可升级。可选的环境变量：

| 变量 | 作用 |
| - | - |
| `IMGPLUG_VERSION` | 安装指定版本，例如 `v0.2.0` |
| `IMGPLUG_INSTALL_DIR` | 安装到其他目录 |
| `IMGPLUG_DOWNLOAD_URL` | 从镜像下载 |

### Windows

在 PowerShell 中运行：

```powershell
irm https://vt-cli.lutaonan.com/install.ps1 | iex
```

它会按你的 CPU（x64 或 ARM）选择对应的构建，校验 SHA-256，安装到 `%LOCALAPPDATA%\Programs\imgplug`，并把该目录加入 `PATH`。上面那些 `IMGPLUG_*` 变量同样可以用来指定版本、目录或镜像。你也可以从 [Releases](https://github.com/djyde/vibetoken-cli/releases) 下载 zip，把 `imgplug.exe` 放到 `PATH` 中的任意位置。

### 从源码安装

```sh
go install github.com/djyde/vibetoken-cli/cmd/imgplug@latest
```

## 为什么用 imgplug

- **一个 CLI 对接所有厂商。** `image`、`video` 和 `speech` 在哪里都使用同样的参数。换厂商只需要改 `-m`。
- **provider 就是插件。** 一个 provider 就是一个 TOML 文件：一份请求模板，加上结果在响应里的位置。不用写代码，不用构建。可以按名称、从文件或从 URL 安装。
- **发送前先检查。** 每个模型都声明了它接受的参数和取值，取值错了会立即报错，而不是等付费请求发出之后。
- **为脚本和 agent 设计。** JSON 输出、稳定的退出码、dry run、本地 task 记录，并且重试不会重复扣费。

官方 provider：`vibetoken`、`routerbase`、`grsai`、`laozhang`。内置协议：OpenAI Images、OpenAI Videos、OpenAI Speech 和 Gemini。

## 文档

完整文档在 <https://vt-cli.lutaonan.com/zh/docs/>，源文件在 [`docs/zh-CN/`](docs/zh-CN/index.md)：

- **开始：**[介绍](docs/zh-CN/introduction.md)、[安装](docs/zh-CN/installation.md)、[认证](docs/zh-CN/authentication.md)、[快速上手](docs/zh-CN/quickstart.md)
- **概念：**[工作原理](docs/zh-CN/how-it-works.md)、[模型与参数](docs/zh-CN/models.md)、[task 与结果](docs/zh-CN/tasks.md)、[输出与退出码](docs/zh-CN/output.md)
- **指南：**[图像](docs/zh-CN/images.md)、[视频](docs/zh-CN/video.md)、[语音](docs/zh-CN/speech.md)、[AI agent](docs/zh-CN/ai-agents.md)、[脚本与 CI](docs/zh-CN/ci.md)
- **插件：**[使用 provider](docs/zh-CN/providers.md)、[编写 provider](docs/zh-CN/writing-providers.md)、[Provider 文件参考](docs/zh-CN/provider-reference.md)
- **命令：**[总览](docs/zh-CN/commands/overview.md)、[image](docs/zh-CN/commands/image.md)、[video](docs/zh-CN/commands/video.md)、[speech](docs/zh-CN/commands/speech.md)、[provider](docs/zh-CN/commands/provider.md)、[models](docs/zh-CN/commands/models.md)、[task](docs/zh-CN/commands/task.md)、[balance](docs/zh-CN/commands/balance.md)
- **资源：**[常见问题](docs/zh-CN/faq.md)、[排错](docs/zh-CN/troubleshooting.md)

如果要参与开发 imgplug 本身，请看 [CONTRIBUTING.zh-CN.md](CONTRIBUTING.zh-CN.md)。
