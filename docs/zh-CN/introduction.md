# 简介

[English](../introduction.md)

imgplug 是一个命令行工具，可以通过任意 AI 厂商生成图像、视频和语音。命令只设计一次；每家厂商以一个 provider 文件的形式接入，由它把命令适配到自己的 API。

## imgplug 是什么？

imgplug 是一个独立的 Go 程序。它为每家厂商提供同样的三个命令 `image`、`video` 和 `speech`，同样的参数，同样的输出。一个 provider 插件就是一个 TOML 文件，告诉它如何调用某一家厂商。官方插件覆盖了 VibeToken、RouterBase、Grsai 和 LaoZhang API；其他任何 API，你都可以自己写一个插件，不需要编译。

它的设计目标是：

- **通用**：所有厂商共用一套参数。换厂商只需要改 `-m`。
- **可插拔**：厂商是数据文件，你可以安装、分享，也可以自己写。
- **适合自动化**：发送前先按模型检查参数，key 存在系统钥匙串里，提交请求从不盲目重试。
- **对 agent 友好**：JSON 输出、稳定的退出码，以及不花钱的 `--dry-run`。

## 为什么用 imgplug？

### 如果你在用 AI 助手

- 用大白话让 Claude Code、Codex 或 Cursor 生成图片、视频或配音，助手会替你运行 imgplug。
- 结果保存在你自己的电脑上；就算关掉窗口，较长的视频也会继续渲染。

### 如果你在写脚本或 CI

- 所有厂商只有一种输出格式、一套退出码。
- key 可以来自环境变量，`IMGPLUG_CONFIG_DIR` 提供隔离的配置，重试是安全的。

### 如果你在写插件

- 接入一家新厂商，只需要把它文档里的请求复制进模板。
- 标准 API 几乎不用写什么：OpenAI Images、Videos、Speech 和 Gemini 都是内置的。

## 常见用法

根据 prompt 和一张参考照片生成图片：

```sh
imgplug image -m grsai:nano-banana-2.1 "make it watercolor" --ref photo.jpg -o out/
```

把首帧变成视频，不必等待：

```sh
imgplug video -m vibetoken:bytedance/seedance-2-i2v "the camera pulls back" --first-frame a.png --no-wait
imgplug task wait <task> -o out/
```

生成配音：

```sh
imgplug speech -m vibetoken:minimax/speech-2.8-hd "Welcome back." --voice English_Graceful_Lady -o hello.mp3
```

找一个模型，看看它接受什么：

```sh
imgplug models list --kind video
imgplug models show laozhang:MiniMax-H3
```

## 下一步

- [安装 imgplug](installation.md)
- [完成第一次生成](quickstart.md)
- [了解插件如何工作](how-it-works.md)
