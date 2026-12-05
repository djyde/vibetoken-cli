# 编写 provider

[English](../writing-providers.md)

一个 provider 就是一个 TOML 文件，写它不需要 Go，也不需要构建。你从厂商的 API 文档里复制请求示例，把其中的值换成 imgplug 的字段，再说明结果在响应里的什么位置。本页以真实的 Grsai 为例，从一个空文件一路写成可用的插件。所有键都列在 [Provider 文件参考](provider-reference.md)中。

## 开始之前

你需要从厂商文档中找到：

- base URL，以及 API key 如何发送；
- 发起生成的请求，以及一个请求体示例；
- 如果是异步 API，查询 task 的请求及其响应；
- 模型 id，以及每个模型接受的选项。

Grsai 的图像 API，摘自它的文档：

```text
POST https://grsaiapi.com/v1/api/generate
Authorization: Bearer sk-…
{"model": "nano-banana-2.1", "prompt": "…", "images": ["https://…"], "aspectRatio": "1:1", "imageSize": "1K", "replyType": "async"}
→ {"id": "6-f671fc51-…", "status": "running"}

GET https://grsaiapi.com/v1/api/result?id=6-f671fc51-…
→ {"id": "…", "status": "succeeded", "results": [{"url": "https://…png"}], "usage": {"credits": 1200}}
   status is running, succeeded, failed, or violation
```

## 1. 给 provider 命名

创建 `grsai.toml`：

```toml
schema = 1
name = "grsai"
title = "Grsai"
base_url = "https://grsaiapi.com"
currency = "credits"

[auth]
type = "bearer"
key_url = "https://grsai.ai/zh/dashboard/api-keys"
```

`name` 是用户在 `-m grsai:…` 和 `provider login grsai` 中输入的名字。imgplug 提示输入 key 时会显示 `key_url`。

## 2. 编写请求

一个 `[apis.<name>]` 表描述一种请求结构。把示例请求体粘贴进来，再把每个值换成模板字段：

```toml
[apis.generate]
submit = "POST /v1/api/generate"
body = '''
{
  "model": {{json .Model}},
  "prompt": {{json .Prompt}},
  {{with .Refs}}"images": [{{range .}}{{json (or .URL .Base64)}},{{end}}],{{end}}
  "aspectRatio": {{json .Aspect}},
  "imageSize": {{json .Size}},
  "replyType": "async",
}
'''
```

这依赖三条规则：

- **每个值都用 `json` 写。** `{{json .Prompt}}` 会给 prompt 加引号并转义，所以 prompt 里的引号和换行不会破坏请求体。数字仍然是数字。
- **未设置的参数会消失。** 空值渲染为 `null`，imgplug 在发送前会删掉所有值为 `null` 的字段。如果用户没有传 `--size`，请求里就没有 `imageSize`。
- **允许尾逗号。** 请求体按 HuJSON 解析，所以 `range` 循环可以在每一项后面都加逗号，你也可以写 `//` 注释。

模板是 Go 的 `text/template`。`{{with .Refs}}…{{end}}` 只在有参考图时才写出 `images` 字段；`{{range .}}` 对每张参考图重复一次。`(or .URL .Base64)` 对 URL 原样发送，对本地文件发送 base64，因为 Grsai 两种都接受。

## 3. 用 --dry-run 检查

这一步还不需要 key。先加一个占位模型（第 5 步会补全），然后预览请求：

```toml
[[models]]
id = "nano-banana-2.1"
kind = "image"
api = "generate"
```

```sh
imgplug --provider-file grsai.toml image -m grsai:nano-banana-2.1 'a "red" fox' --aspect 16:9 --ref https://example.com/a.png --dry-run
```

```json
{
  "body": {
    "aspectRatio": "16:9",
    "images": ["https://example.com/a.png"],
    "model": "nano-banana-2.1",
    "prompt": "a \"red\" fox",
    "replyType": "async"
  },
  "dry_run": true,
  "method": "POST",
  "url": "https://grsaiapi.com/v1/api/generate"
}
```

把它和厂商的示例对比。如果模板渲染出的 JSON 不合法，错误信息会带行号显示渲染后的文本。

## 4. 读取结果

告诉 imgplug 如何轮询，以及各项内容在响应中的位置：

```toml
[apis.generate]
# … submit and body as above
poll = "GET /v1/api/result?id={{urlquery .RawID}}"

[apis.generate.result]
id = "id"                      # in the submit response
status = "status"
done = ["succeeded"]
failed = ["failed", "violation"]
outputs = "results[].url"
error = "error"
cost = "usage.credits"
```

路径用点分隔，`[]` 表示进入数组的每个元素：`results[].url` 会收集所有 URL。`poll` 路径中的 `.ID` 已经做过路径转义；在查询字符串中请用 `{{urlquery .RawID}}`。

既不在 `done` 也不在 `failed` 中的状态值，例如 `running`，表示 task 仍在进行。没有 `poll` 的 API 是同步的：提交请求的响应中已经包含结果。

## 5. 声明模型

每个模型声明自己接受哪些参数。其他参数 imgplug 会在发送请求前拒绝：

```toml
[[models]]
id = "nano-banana-2.1"
kind = "image"
api = "generate"
supports = { aspect = ["auto", "1:1", "16:9", "9:16", "4:3", "3:4", "21:9"], size = ["1K", "2K", "4K"], ref = 14 }
```

| 值 | 含义 |
| - | - |
| `true` | 任意值 |
| `["a", "b"]` | 其中之一，比较时不区分大小写；发送的是列出的写法 |
| `"4..15"` | 此范围内的整数 |
| `14` | 最多这么多个文件 |

不在 `supports` 中的参数会被拒绝：现在 `--n 2` 会报错 `grsai:nano-banana-2.1 does not support --n (it supports --aspect, --ref, --size)`。完全没有 `supports` 的模型会不加检查地发送参数，并给出警告。

## 6. 实际试一下

```sh
imgplug provider add ./grsai.toml
imgplug provider login grsai
imgplug image -m grsai:nano-banana-2.1 "a red fox in the snow" --aspect 16:9 -o out/ -v
```

`-v` 会记录每个 HTTP 请求和响应状态。检查 task 是否完成、文件是否保存、费用是否显示。然后试一个失败的情况，比如厂商会拒绝的 prompt，检查错误信息是否能正确传出来。

整个插件就是这些。完成后的文件是 [`providers/grsai.toml`](../../providers/grsai.toml)。

## 常见情况

### 厂商实现了标准 API

让模型指向一个内置协议，省掉模板：

```toml
[[models]]
id = "gemini-nano-banana-2.1"
kind = "image"
api = "gemini"
```

内置的有：`openai-images`、`openai-videos`、`openai-speech` 和 `gemini`。一个文件可以把它们和自己的 API 混用；见 [`providers/laozhang.toml`](../../providers/laozhang.toml)。[参考文档](provider-reference.md#内置协议)列出了每个协议能发送哪些参数。

### 输入放在带角色的数组里

有些 API 要求所有输入都作为同一个列表中的项，比如 MiniMax H3 的 `content`。每个输入写一项，可选的用 `with`，可重复的用 `range`：

```toml
body = '''
{
  "model": {{json .Model}},
  "content": [
    {"type": "text", "text": {{json .Prompt}}},
    {{with .FirstFrame}}{"type": "image_url", "role": "first_frame", "image_url": {"url": {{json .URL}}}},{{end}}
    {{range .Refs}}{"type": "image_url", "role": "reference_image", "image_url": {"url": {{json .URL}}}},{{end}}
  ],
  "resolution": {{json (upper .Resolution)}},
}
'''
media = "url"
```

`upper` 把 imgplug 的 `768p` 变成这个 API 要求的 `768P`。`media = "url"` 告诉 imgplug 这个 API 只能拉取公开 URL，所以本地文件会被拒绝并给出明确提示，而不是得到一个厂商报错。

### 模型来自厂商的 API

用 `[catalog]` 代替 `[[models]]` 列出模型，并用 `[catalog.detail]` 把每个模型的参数 schema 转换成 `supports`。VibeToken 插件两样都用了；见 [`providers/vibetoken.toml`](../../providers/vibetoken.toml) 和[模型目录](provider-reference.md#模型目录)。`[[models]]` 中的模型会覆盖 catalog 中的同名模型，所以你可以手动修正某个模型。

### 同一个 API 下的模型字段名不同

如果大多数模型叫 `aspect_ratio`，但有些叫 `ratio`，就给这些模型加一个 `fields` 条目，并用 `default` 写出字段名：

```toml
body = '''{ {{json (default "aspect_ratio" .Fields.aspect)}}: {{json .Aspect}} }'''

[[models]]
id = "seedance-2"
fields = { aspect = "ratio" }
# …
```

### 一家厂商，多个区域

```toml
[hosts]
cn = "https://grsai.dakka.com.cn"
```

用户用 `imgplug provider host grsai cn` 切换。

### 同一后端上的两个服务

继承全部内容，只改不同的部分：

```toml
schema = 1
extends = "vibetoken"
name = "routerbase"
base_url = "https://routerbase.com"
currency = "USD"
```

### 重试与重复扣费

如果 API 通过某个请求头对提交去重，就声明它。imgplug 会在每次提交时发送一个新的 key，并在网络错误和服务器错误后安全地重试：

```toml
idempotency = "Idempotency-Key"
```

没有声明时，imgplug 从不重试提交，因为厂商可能已经启动了第一次请求，并为它计费。

## provider 做不到的事

- 发送 imgplug 命令行之外的参数。厂商独有的选项是有意不支持的，这样 CLI 在哪里都保持一致。
- 对请求签名，比如 AK/SK 或 JWT 认证。只支持 bearer token、自定义请求头或查询参数。
- 根据复杂逻辑分支。模板有 `if`、`with` 和 `range`，但如果某家厂商需要的远不止这些，它很可能适合做成内置协议；请提一个 issue。

## 分享

provider 只是一个文件，你可以用任何方式分享：一个仓库、一个 gist、一个 release 附件。用户用 `imgplug provider add <url>` 安装。想加入官方列表，就提一个 pull request，把它加到 [`providers/`](../../providers)。

分享之前，检查：

- [ ] 每个 API 的 `--dry-run` 输出都与厂商文档中的请求一致；
- [ ] 每类模型都能真实生成成功并保存文件；
- [ ] 失败的 task 能显示厂商的错误信息；
- [ ] 每个模型都有 `supports`，不支持的参数会被拒绝；
- [ ] `key_url` 指向用户创建 key 的页面。
