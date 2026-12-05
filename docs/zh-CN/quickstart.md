# 快速上手

[English](../quickstart.md)

从安装到生成第一张图，只需要四条命令。本页使用 VibeToken provider；其他 provider 的用法完全相同。

## 1. 安装

```sh
curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash
```

Windows 以及其他安装方式，见[安装](installation.md)。

## 2. 添加 provider

imgplug 本身不认识任何厂商，由 provider 插件告诉它如何调用某一家。安装官方的 VibeToken 插件：

```sh
imgplug provider add vibetoken
```

其他官方插件有 `routerbase`、`grsai` 和 `laozhang`。你也可以从文件或 URL 安装插件，见[使用 provider](providers.md)。

## 3. 保存 API key

```sh
imgplug provider login vibetoken
```

在隐藏输入的提示符中粘贴 key。它会存进系统钥匙串，每个 provider 一条。在 CI 中，改为设置 `IMGPLUG_VIBETOKEN_KEY`，见[认证](authentication.md)。

## 4. 生成

```sh
imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a red apple on a white table" --aspect 1:1 -o out/
```

`-m` 指定 provider 和模型，中间用冒号分隔。imgplug 提交 task，等待它完成，然后把图片保存到 `out/`：

```text
submitted image task 272c496cf2cc (remote id 5d3d823c-…)
272c496cf2cc: succeeded after 13s
saved out/272c496cf2cc.jpg
task:       272c496cf2cc
provider:   vibetoken
model:      bytedance/seedream-5.0-flash
status:     succeeded
cost:       0.084 CNY
out/272c496cf2cc.jpg
```

## 下一步

- 查找模型，并查看每个模型接受哪些参数：先运行 `imgplug models list`，再运行 `imgplug models show <provider>:<model>`。见[模型与参数](models.md)。
- 换一个 provider，其他什么都不用改：`-m grsai:nano-banana-2.1`。
- 生成视频和语音：[视频](video.md)、[语音](speech.md)。
- 接入一家还没有插件的厂商：[编写 provider](writing-providers.md)。
