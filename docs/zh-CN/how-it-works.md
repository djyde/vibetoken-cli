# 工作原理

[English](../how-it-works.md)

imgplug 把媒体生成拆成两部分：一个对所有厂商都相同的命令行，以及把它翻译成各家厂商 API 的 provider 插件。

## 命令行是固定的

生成命令有三个：`image`、`video` 和 `speech`，共用一套参数：`--aspect`、`--size`、`--resolution`、`--duration`、`--ref`、`--first-frame`、`--voice` 等。每个参数只有一种格式：宽高比总是 `16:9` 这样，分辨率总是 `720p` 这样，时长总是整数秒。

返回的内容也是固定的：一个 task，带有状态、结果文件、费用和错误信息。退出码对所有厂商都一样。

所以脚本或 AI agent 只需要学一次这个 CLI。把任务从一家厂商换到另一家，只需要改 `-m`，别的都不用动：

```sh
imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a fox" --aspect 16:9
imgplug image -m grsai:nano-banana-2.1                  "a fox" --aspect 16:9
imgplug image -m laozhang:gemini-nano-banana-2.1        "a fox" --aspect 16:9
```

## provider 是插件

一个 provider 就是一个 TOML 文件，它说明：

- API 在哪里，如何认证；
- 如何用模板把 imgplug 的固定输入转换成厂商的请求体；
- task id、状态、结果文件、错误和费用分别在厂商响应的什么位置；
- 有哪些模型，每个模型接受哪些参数和取值。

插件是数据，不是代码。不需要编译，安装插件就是复制一个文件：

```sh
imgplug provider add vibetoken                      # an official plugin
imgplug provider add ./my-vendor.toml               # your own
imgplug provider add https://example.com/x.toml     # someone else's
```

imgplug 程序本身不包含任何厂商逻辑。VibeToken、RouterBase、Grsai 和 LaoZhang 都是仓库 [`providers/`](../../providers) 目录下普通的插件文件，用的是任何人都可以使用的同一种格式。

## 常见 API 的内置协议

很多厂商照搬同样几个公开 API。imgplug 内置了这些 API，插件可以直接按名称让模型使用某个协议，而不必自己写模板：

| 协议 | API |
| - | - |
| `openai-images` | OpenAI Images：generations 和 edits |
| `openai-videos` | OpenAI Videos |
| `openai-speech` | OpenAI 文字转语音 |
| `gemini` | 输出图像的 Gemini `generateContent` |

一个插件可以随意混用它们。LaoZhang 插件把 Gemini 模型交给 `gemini`，把 GPT Image 交给 `openai-images`，把 MiniMax H3 交给它自己的模板。

## 发送前先检查

每个模型都声明了它支持的参数及其允许的取值。imgplug 在发出任何请求之前就用它来检查你的命令，所以取值错误会立即报错，而不是在一次付费请求之后：

```text
$ imgplug video -m laozhang:MiniMax-H3 "a cat" --resolution 1080p
error: laozhang:MiniMax-H3: --resolution 1080p is not supported; use one of: 768p, 2k
```

插件可以手写这些声明，也可以从厂商的 API 读取。VibeToken 插件会在第一次使用某个模型时读取它的参数 schema。

## 各部分在哪里运行

```text
you / your agent
   │  imgplug image -m grsai:nano-banana-2.1 "a fox" --aspect 16:9
   ▼
imgplug  ── parses flags, checks them against the model's supports
   │
   ├─ grsai.toml  ── renders the request body, says where the answer is
   │
   ▼
vendor API  ── submit, then poll until done
   │
   ▼
imgplug  ── records the task, downloads results, prints the same output for every vendor
```

API key、task 记录、等待、下载、重试和输出格式都由 imgplug 负责，所以每个插件都能直接获得这些能力。
