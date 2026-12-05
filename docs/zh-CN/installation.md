# 安装

[English](../installation.md)

imgplug 是一个独立的二进制文件，不需要安装任何运行时。它支持 macOS、Linux 和 Windows，x64 和 ARM 均可。

## macOS 和 Linux

```sh
curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash
```

脚本会选择适合你系统的版本，校验 SHA-256，然后把 `imgplug` 安装到 `~/.local/bin`。再运行一次即可升级。

| 变量 | 作用 |
| - | - |
| `IMGPLUG_VERSION` | 安装指定版本，例如 `v0.2.0` |
| `IMGPLUG_INSTALL_DIR` | 安装到其他目录 |
| `IMGPLUG_DOWNLOAD_URL` | 从镜像下载 |

```sh
IMGPLUG_INSTALL_DIR="$HOME/bin" curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash
```

## Windows

在 PowerShell 中运行：

```powershell
irm https://vt-cli.lutaonan.com/install.ps1 | iex
```

它会选择适合你 CPU 的版本，校验 SHA-256，安装到 `%LOCALAPPDATA%\Programs\imgplug`，并把这个目录加入 `PATH`。同样可以用这些 `IMGPLUG_*` 变量指定版本、目录或镜像。

## 手动下载

从 [Releases](https://github.com/djyde/vibetoken-cli/releases) 下载适合你系统的压缩包，把 `imgplug`（或 `imgplug.exe`）放到 `PATH` 中的任意目录。

## 从源码安装

装好 Go 之后：

```sh
go install github.com/djyde/vibetoken-cli/cmd/imgplug@latest
```

## 验证安装

```sh
imgplug version
```

如果 shell 找不到 `imgplug`，说明安装目录不在 `PATH` 中；安装脚本会打印出需要加到 shell 配置文件里的那一行。

## 卸载

删除二进制文件即可。如果还想删除 provider、存在文件中的 key 和 task 记录，再删除[使用 provider](providers.md#文件位置) 中列出的配置目录。存在系统钥匙串中的 key 要在删除二进制文件之前用 `imgplug provider logout <name>` 删除。

## 下一步

- [保存 provider 的 key](authentication.md)
- [完成第一次生成](quickstart.md)
