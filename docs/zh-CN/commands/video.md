# video

[English](../../commands/video.md)

根据 prompt、帧图片或参考图生成视频。

## 快速上手

```sh
imgplug video -m vibetoken:bytedance/seedance-2-t2v "a cat playing piano" --duration 5 --aspect 16:9
imgplug video -m laozhang:MiniMax-H3 "camera zooms out" --first-frame https://example.com/a.png --resolution 768p --duration 6
```

## 用法

```sh
imgplug video [prompt...] -m <provider:model> [flags]
```

prompt 可以作为参数传入，也可以用 `--prompt` 传入，或者传 `-` 从 stdin 读取。

## 参数

| 参数 | 含义 |
| - | - |
| `-m`, `--model` | `provider:model`，或默认 provider 的某个模型（必填） |
| `-p`, `--prompt` | prompt，或 `-` 表示从 stdin 读取 |
| `--aspect` | 宽高比 `W:H`，例如 `16:9` |
| `--resolution` | `480p`、`720p`、`1080p`、`2k`、`4k` |
| `--duration` | 时长，整数秒 |
| `--audio` | 生成音轨；`--audio=false` 关闭 |
| `--first-frame` | 首帧图片：URL 或文件 |
| `--last-frame` | 尾帧图片：URL 或文件 |
| `--ref` | 参考图：URL 或文件；可重复 |
| `--seed` | 随机种子 |
| `--negative` | 不希望出现的内容 |
| `-o`, `--out` | 把结果保存到这个目录；只有一个结果时，也可以是文件 |
| `--no-wait` | 提交后立即返回 |
| `--timeout` | 等待结果的时长（默认 20m） |
| `--poll-interval` | 查询状态的间隔（默认取 provider 的设置，或 5s） |

此外还有[全局参数](overview.md#全局参数)。每个模型只接受其中一部分；`imgplug models show <provider:model>` 会列出是哪些。

## 另见

- [视频指南](../video.md)
- [task wait](task.md#task-wait)
