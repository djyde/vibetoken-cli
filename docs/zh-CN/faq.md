# 常见问题

[English](../faq.md)

常见问题的简短回答。

## provider 是什么？

把 imgplug 连接到某一家厂商 API 的插件。它就是一个 TOML 文件，说明 API 在哪里、如何构造请求、结果在哪里。见[工作原理](how-it-works.md)。

## 支持哪些服务？

官方 provider 有 VibeToken、RouterBase、Grsai 和 LaoZhang API。其他任何 API 都可以通过一个 provider 文件接入，见[编写 provider](writing-providers.md)。

## 需要会写代码吗？

不需要。用给 AI 助手的安装提示词安装 imgplug，然后告诉助手你想要什么就行。编写新的 provider 也只需要 API 文档和一个文本编辑器，不用编程。

## imgplug 免费吗？

免费，源码在 [GitHub](https://github.com/djyde/vibetoken-cli) 上。你生成的内容按各家厂商的价格，从你自己的账户付费。

## 我的 API key 存在哪里？

存在系统钥匙串中（macOS 钥匙串、Windows 凭据管理器、Linux 上的 Secret Service），每个 provider 一条；或者存在你自己设置的环境变量中。key 只会发送给对应的 provider。见[认证](authentication.md)。

## 能配合 Claude Code、Codex 或 Cursor 使用吗？

能，任何能运行终端命令的助手都可以。见 [AI agent](ai-agents.md)。

## 怎么换到另一家厂商？

安装它的 provider，登录，然后改 `-m`。只要新模型支持你用到的参数，你的参数和脚本都不用变；`imgplug models show` 会告诉你。

## 命令失败了还会扣费吗？

被 imgplug 检查拦下的命令（退出码 2）不会发送任何请求。厂商已经运行但失败的 task，是否计费取决于该厂商的规则。imgplug 从不重新提交可能启动第二个付费 task 的请求，见[重试与重复扣费](output.md#重试与重复扣费)。

## 可以同时使用 VibeToken 和 RouterBase 吗？

可以。每个 provider 有自己的 key，所以两个都可以安装，每条命令用 `-m vibetoken:…` 或 `-m routerbase:…` 选择其中一个。

## 支持 3D 或音乐吗？

暂时不支持。imgplug 只生成图像、视频和语音。
