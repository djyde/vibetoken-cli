# 故障排查

[English](../troubleshooting.md)

常见错误及解决办法。在任何命令后加 `-v` 会记录每个 HTTP 请求，可以看到发出了什么、收到了什么。

## `command not found: imgplug`

安装目录不在 `PATH` 中。macOS 和 Linux 的安装脚本使用 `~/.local/bin`；把它加到 shell 配置文件里：

```sh
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
```

然后打开一个新终端。在 Windows 上，安装后打开一个新的 PowerShell 窗口。

## `provider "x" is not installed`

```text
error: provider "grsai" is not installed; install it with: imgplug provider add grsai
```

运行它建议的命令。继承另一个 provider 的 provider，比如 `routerbase`，还需要安装它的父 provider。

## `no API key for x`（退出码 3）

没有找到 key。运行 `imgplug provider login <name>`，或者设置 `IMGPLUG_<NAME>_KEY`。如果你已经登录过，可能是 key 被厂商拒绝了；从厂商控制台拿一个新 key 再登录一次。

在无法访问系统钥匙串的沙箱中，比如某些 AI 助手，请使用环境变量或 `provider login --file`。

## `--x is not supported`（退出码 2）

```text
error: laozhang:MiniMax-H3: --resolution 1080p is not supported; use one of: 768p, 2k
```

模型不接受这个参数或取值。从错误信息中选一个，或者用 `imgplug models show <provider:model>` 查看模型接受的全部参数。没有发送任何请求。

## `x has no model "y"`

用 `imgplug models list --provider <name>` 检查拼写。如果厂商最近才加了这个模型，运行 `imgplug models refresh <name>`。

## 等待超时（退出码 8）

task 仍在 provider 那边运行。用下面的命令取结果：

```sh
imgplug task wait <task> -o out/
```

生成较长的视频时，调大 `--timeout`。

## 被限流（退出码 5）或余额不足（退出码 6）

imgplug 已经针对限流重试过了。等一分钟再运行。余额不足就去厂商那里充值；`imgplug balance` 会显示剩余额度。

## 提交后出现网络错误（退出码 9）

task 可能已经在 provider 那边启动了。再次运行命令之前，先查看厂商的控制台或 `imgplug task list`，以免付两次钱。

## 本地文件被拒绝

有些 API 只接受公开的 `https://` URL 作为输入图片。把文件上传到某个公开的地方，再传入 URL。

## 仍然无法解决

在 [GitHub](https://github.com/djyde/vibetoken-cli/issues) 上提一个 issue，附上命令、同一条命令加 `-v` 的输出，以及 `imgplug version`。粘贴任何内容前，请先删掉其中的 API key。
