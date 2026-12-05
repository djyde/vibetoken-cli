# 图像

[English](../images.md)

根据 prompt 生成图像，用参考图编辑图像，并保存结果。所有 provider 的参数都一样。

## 根据 prompt 生成

```sh
imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a red apple on a white table" --aspect 1:1 -o out/
```

指定形状和尺寸：

```sh
imgplug image -m grsai:nano-banana-2.1 "a mountain lake at dawn" --aspect 16:9 --size 2K -o out/
```

`--aspect` 接受 `W:H`（例如 `16:9`）或 `auto`。`--size` 接受 `1K`、`2K`、`4K` 或 `WIDTHxHEIGHT`，具体取决于模型。

## 用参考图编辑

用 `--ref` 传入一张或多张图片，可以是 URL 或本地文件，再描述你想要的改动：

```sh
imgplug image -m grsai:nano-banana-2.1 "make it watercolor" --ref photo.jpg -o out/
imgplug image -m vibetoken:bytedance/seedream-5.0-flash-edit \
  "put the sofa from image 2 against the wall in image 1" --ref room.jpg --ref sofa.jpg -o out/
```

有些 API 只接受公开的 URL；对这些模型传入本地文件会被拒绝，并给出相应的提示。

## 一次生成多张

```sh
imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a logo for a coffee shop" -n 4 -o logos/
```

文件会保存为 `<task>-1.<ext>`、`<task>-2.<ext>`，依此类推。

## 较长的 prompt

用 `-` 从文件或其他命令读取 prompt：

```sh
cat prompt.txt | imgplug image -m vibetoken:bytedance/seedream-5.0-flash - -o out/
```

## 参数

| 参数 | 格式 |
| - | - |
| `--aspect` | `W:H`（例如 `16:9`）或 `auto` |
| `--size` | `1K`、`2K`、`4K` 或 `WIDTHxHEIGHT` |
| `-n`, `--n` | 图片数量 |
| `--ref` | 参考图，URL 或文件；可重复传入多张 |
| `--seed` | 整数 |
| `--negative` | 不希望出现的内容 |

每个模型只支持其中一部分；`imgplug models show <provider:model>` 会列出是哪些。`image` 的完整参数见[命令参考](commands/image.md)。

## 小贴士

- 先加 `--dry-run` 运行一次，不花钱就能看到请求内容。
- Gemini 模型返回的是图片数据而不是链接；imgplug 总会保存这些文件，保存到 `-o` 指定的位置或当前目录。
