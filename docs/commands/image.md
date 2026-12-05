# image

[中文](../zh-CN/commands/image.md)

Generate images from a prompt, optionally with reference images.

## Quick start

```sh
imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 16:9 -o out/
imgplug image -m grsai:nano-banana-2.1 "make it watercolor" --ref photo.jpg --size 2K
```

## Usage

```sh
imgplug image [prompt...] -m <provider:model> [flags]
```

Pass the prompt as arguments, with `--prompt`, or as `-` to read stdin.

## Flags

| Flag | Meaning |
| - | - |
| `-m`, `--model` | `provider:model`, or a model of the default provider (required) |
| `-p`, `--prompt` | Prompt, or `-` for stdin |
| `--aspect` | Aspect ratio `W:H`, such as `16:9`, or `auto` |
| `--size` | `1K`, `2K`, `4K`, or `WIDTHxHEIGHT` |
| `-n`, `--n` | Number of images |
| `--ref` | Reference image: URL or file; repeatable |
| `--seed` | Random seed |
| `--negative` | What to leave out |
| `-o`, `--out` | Save results into this directory, or to this file when there is one result |
| `--no-wait` | Return right after submitting |
| `--timeout` | How long to wait for the result (default 20m) |
| `--poll-interval` | Time between status checks (default: the provider's, or 3s) |

Plus the [global flags](overview.md#global-flags). A model accepts only some of these; `imgplug models show <provider:model>` lists which.

## See also

- [Images guide](../images.md)
- [Tasks and results](../tasks.md)
