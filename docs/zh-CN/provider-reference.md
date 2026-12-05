# Provider 文件参考

[English](../provider-reference.md)

provider 文件可以包含的所有键。分步讲解见[编写 provider](writing-providers.md)。未知的键会报错，所以拼写错误会在 `provider add` 时失败，而不是被忽略。

## 顶层

| 键 | 必填 | 含义 |
| - | - | - |
| `schema` | 是 | 文件格式版本。总是 `1`。 |
| `name` | 是 | 小写字母、数字和短横线。用于 `-m name:model`、`provider login name` 和 `$IMGPLUG_<NAME>_KEY`。 |
| `title` | | 显示名称。 |
| `base_url` | 是，除非继承而来 | API 的 origin。文件中的路径都相对于它。 |
| `currency` | | 费用的单位，例如 `USD`、`CNY` 或 `credits`。 |
| `extends` | | 要继承的另一个已安装 provider 的名称。 |

## `[auth]`

| 键 | 含义 |
| - | - |
| `type` | `bearer`（默认）发送 `Authorization: Bearer <key>`；`header` 把 key 放在 `header` 指定的请求头中发送；`query` 把它作为 `query` 指定的查询参数添加。 |
| `header` | 请求头名称，用于 `type = "header"`，例如 `x-goog-api-key`。 |
| `query` | 参数名称，用于 `type = "query"`。 |
| `env` | 额外读取 key 的环境变量，例如 `LAOZHANG_API_KEY`。`$IMGPLUG_<NAME>_KEY` 总是最先读取。 |
| `key_url` | 用户创建 key 的地址；`provider login` 会显示它。 |

## `[hosts]`

按名称列出的备用 origin，用 `imgplug provider host <name> <host>` 选择：

```toml
[hosts]
cn = "https://grsai.dakka.com.cn"
```

## `[apis.<name>]`

一种请求结构。模型通过 `api = "<name>"` 按名称引用它。

| 键 | 含义 |
| - | - |
| `submit` | `"METHOD /path"`，是模板。发起生成。 |
| `body` | JSON 请求体模板。没有请求体的请求可以省略。 |
| `poll` | `"METHOD /path"`，是模板。查询 task。同步 API 省略。 |
| `poll_every` | 两次轮询的间隔，例如 `"10s"`。图像和语音默认 3s，视频默认 5s。 |
| `media` | API 对输入文件只接受公开 URL 时设为 `"url"`；此时本地文件会被拒绝。 |
| `idempotency` | 请求头名称，用于 API 按其中的 key 对提交去重的情况。设置后 imgplug 每次提交都发送一个新的 UUID，并在网络错误和服务器错误后重试提交。不设置时，提交从不重试。 |

### `[apis.<name>.result]`

各个值在响应中的位置。路径是用点分隔的键；`[]` 表示进入数组的每个元素，例如 `data[].url` 或 `candidates[].content.parts[]`。

| 键 | 读取自 | 含义 |
| - | - | - |
| `id` | 提交响应 | task id。有 `poll` 时必填。 |
| `status` | 提交和轮询响应 | 状态值。 |
| `done` | | 表示成功的状态值。 |
| `failed` | | 表示失败的状态值。其他任何值都表示仍在运行。 |
| `outputs` | | 结果 URL 的路径。 |
| `outputs_base64` | | 结果数据的路径，格式为 base64 或 `data:` URI。 |
| `error` | | 错误信息的路径。 |
| `cost` | | 费用的路径，是以 `currency` 为单位的数字。 |

没有 `status` 的同步 API 在有输出时视为成功。成功但没有输出会被报告为失败，错误信息取 `error`，没有则取响应体。

## 模板

模板是 Go 的 [`text/template`](https://pkg.go.dev/text/template)。

### 请求体规则

1. 每个值都用 `json` 写。它会转义字符串，并保持数字和布尔值的类型。nil、空字符串和空列表渲染为 `null`。
2. 渲染出的文本按 [HuJSON](https://github.com/tailscale/hujson) 解析：允许尾逗号，以及 `//` 和 `/* */` 注释。
3. 发送前会删除所有值为 `null` 的字段，以及数组中所有 `null` 元素。

### 函数

| 函数 | 作用 |
| - | - |
| `json` | 把值编码为 JSON，空值编码为 `null`。 |
| `upper`, `lower` | 转换大小写。 |
| `default` | `{{default "x" .V}}` 的结果是 `.V`；`.V` 为空时是 `"x"`。 |
| `urlquery` | 按查询字符串转义。 |

Go 的内置函数同样可用：`if`、`with`、`range`、`or`、`and`、`eq`、`print`、`len`、`index`。

### 字段

| 字段 | 类型 | 来源 |
| - | - | - |
| `.Kind` | string | `image`、`video` 或 `speech` |
| `.Model` | string | 模型 id，不含 provider |
| `.Prompt` | string | prompt；对语音而言是要朗读的文字 |
| `.Negative` | string | `--negative` |
| `.Aspect` | string | `--aspect`，例如 `16:9` |
| `.Size` | string | `--size` |
| `.Resolution` | string | `--resolution`，小写，例如 `720p` |
| `.Duration`, `.N`, `.Seed` | 整数或 nil | `--duration`、`--n`、`--seed` |
| `.Audio` | 布尔值或 nil | `--audio` |
| `.Voice`, `.Format` | string | `--voice`、`--format` |
| `.Speed` | 数字或 nil | `--speed` |
| `.Refs` | 文件列表 | `--ref` |
| `.FirstFrame`, `.LastFrame` | 文件或 nil | `--first-frame`、`--last-frame` |
| `.Fields` | map | 模型的 `fields` |
| `.ID` | string | task id，已做路径转义；仅用于 `poll` |
| `.RawID` | string | 原样返回的 task id；仅用于 `poll` |

当模型在 `supports` 中列出了允许的取值时，字段中是列出的写法：如果模型列出的是 `720P`，用户输入的 `720p` 就会变成 `720P`。

每个文件包含：

| 字段 | 含义 |
| - | - |
| `.URL` | 远程 URL；本地文件为空 |
| `.Base64` | base64 编码的文件数据 |
| `.DataURI` | `data:<mime>;base64,<data>` |
| `.MIME` | 媒体类型 |

只有模板用到 `.Base64` 或 `.DataURI` 时才会读取本地文件。对 URL 使用它们会报错，所以要两者都接受时写 `(or .URL .Base64)`。

## `[[models]]`

| 键 | 含义 |
| - | - |
| `id` | 模型 id，按厂商的写法。 |
| `kind` | `image`、`video` 或 `speech`。 |
| `api` | 一个 `[apis]` 名称或内置协议。 |
| `supports` | 模型接受的参数；见下文。 |
| `fields` | 每个模型自己的模板取值，通过 `.Fields.<key>` 读取。通常是不同模型之间不一样的厂商字段名。 |

### `supports`

键是参数名，用下划线连接：`aspect`、`size`、`resolution`、`duration`、`n`、`seed`、`negative`、`audio`、`voice`、`speed`、`format`、`ref`、`first_frame`、`last_frame`。

| 值 | 含义 |
| - | - |
| `true` | 任意值 |
| `false` 或不写 | 不支持 |
| 列表 | 允许的取值，比较时不区分大小写 |
| `"min..max"` | 整数范围 |
| 数字 | 用于文件类参数：最多的文件数 |

模型不支持的参数会在发出任何请求之前被拒绝。没有 `supports` 的模型会发送其 API 能承载的任何参数，并给出警告。

## 内置协议

把它们用作 `api` 的值。每个协议能发送的参数是固定的；其他参数都会被拒绝。

| 协议 | 请求 | 参数 |
| - | - | - |
| `openai-images` | `POST /v1/images/generations`（JSON）；带 `--ref` 时为 `POST /v1/images/edits`（multipart，字段 `image[]`）。结果取自 `data[].url` 或 `data[].b64_json`。 | `--size`、`--n`、`--ref` |
| `openai-videos` | `POST /v1/videos`（有首帧时为带 `input_reference` 的 multipart）；轮询 `GET /v1/videos/{id}`；下载 `video_url` 或 `GET /v1/videos/{id}/content`。 | `--duration`（作为 `seconds`）、`WIDTHxHEIGHT` 形式的 `--resolution`（作为 `size`）、`--first-frame` |
| `openai-speech` | `POST /v1/audio/speech`；响应体就是音频。 | `--voice`、`--speed`、`--format`（作为 `response_format`） |
| `gemini` | `POST /v1beta/models/{model}:generateContent`，带 `responseModalities: ["IMAGE"]`；本地文件作为 `inlineData`，URL 作为 `fileData`；跳过思考过程中的图像。 | `--aspect`、`--size`、`--ref` |

认证仍然来自 provider 的 `[auth]`，所以 `gemini` 既能用 Google 的 `x-goog-api-key`，也能用使用 bearer token 的网关。

## 模型目录

`[catalog]` 从厂商处读取模型列表。`[[models]]` 中的模型优先于 id 相同的目录模型。

| 键 | 含义 |
| - | - |
| `get` | 列表请求的路径。 |
| `items` | 模型数组的路径；响应本身就是数组时留空。 |
| `id` | 条目中 id 的路径。默认 `id`。 |
| `kind` | 条目中厂商模态的路径。 |
| `kinds` | 从厂商模态到 imgplug kind 的映射，例如 `{ audio = "speech" }`。 |
| `apis` | 从 kind 到所用 API 的映射。kind 不在此映射中的模型会被跳过。 |
| `cache` | 列表保留多久，例如 `"6h"`。默认 24h。 |

### `[catalog.detail]`

在使用或查看某个模型时读取它的参数，并转换成 `supports` 和 `fields`。

| 键 | 含义 |
| - | - |
| `get` | 路径模板；`.ID` 是转义后的模型 id。 |
| `template` | 基于详情响应的模板，渲染出 `{"supports": {...}, "fields": {...}}`。与请求体模板不同，缺失的键没有问题，会渲染为空。 |
| `cache` | 默认 24h。 |

示例，取自 VibeToken 插件：

```toml
[catalog.detail]
get = "/api/v1/models/{{.ID}}"
template = '''
{{$f := .parameter_schema.fields}}
{
  "supports": {
    {{with or $f.aspect_ratio $f.ratio}}"aspect": {{json .rules.values}},{{end}}
    {{with $f.duration}}{{with .rules}}"duration": "{{.min}}..{{.max}}",{{end}}{{end}}
  },
  "fields": { {{if $f.ratio}}"aspect": "ratio",{{end}} },
}
'''
```

如果详情请求失败，imgplug 会给出警告，并不加检查地发送参数。

## `[balance]`

| 键 | 含义 |
| - | - |
| `get` | 余额请求的路径。 |
| `amount` | 金额的路径。 |
| `currency` | 币种的路径；没有时使用顶层的 `currency`。 |

## `extends`

带有 `extends = "<parent>"` 的 provider 以父 provider 为基础，并覆盖：

- `title`、`base_url`、`currency`，以及它设置的每个 `[auth]` 键；
- `[hosts]`、`[catalog]` 和 `[balance]`，按整个表覆盖；
- 名称或 id 相同的 `[apis.<name>]` 和 `[[models]]` 条目；其他条目则追加。

父 provider 必须已安装。
