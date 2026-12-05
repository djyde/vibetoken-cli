# speech

[English](../../commands/speech.md)

把文字转成语音。

## 快速上手

```sh
imgplug speech -m vibetoken:minimax/speech-2.8-hd "Welcome back." --voice English_Graceful_Lady -o hello.mp3
```

## 用法

```sh
imgplug speech [text...] -m <provider:model> [flags]
```

文本可以作为参数传入，也可以用 `--prompt` 传入，或者传 `-` 从 stdin 读取。

## 参数

| 参数 | 含义 |
| - | - |
| `-m`, `--model` | `provider:model`，或默认 provider 的某个模型（必填） |
| `-p`, `--prompt` | 文本，或 `-` 表示从 stdin 读取 |
| `--voice` | 音色 id |
| `--speed` | 语速，例如 `1.2` |
| `--format` | 音频格式，例如 `mp3` 或 `wav` |
| `-o`, `--out` | 把结果保存到这个文件或目录（默认为当前目录） |
| `--timeout` | 等待结果的时长（默认 20m） |
| `--poll-interval` | 查询状态的间隔，用于以 task 方式生成语音的 provider |

此外还有[全局参数](overview.md#全局参数)。`imgplug models show <provider:model>` 会列出模型的音色和格式。

## 另见

- [语音指南](../speech.md)
