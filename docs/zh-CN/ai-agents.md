# AI agent

[English](../ai-agents.md)

Claude Code、Codex、Cursor 以及其他能运行命令的助手都能很好地使用 imgplug，因为它的命令、输出和退出码对每个 provider 都一样。agent 只要学一次，就能使用你安装的任何 provider。

## 让 agent 帮你安装

[首页](https://vt-cli.lutaonan.com/zh/)上的**让 AI 助手安装**按钮会复制一段给 agent 的提示词。agent 会安装 imgplug，请你自己添加 provider 并登录，再把下面的说明加进它自己的笔记里。

## 把 CLI 交给你的 agent

把下面的内容粘贴到 agent 的说明文件中，例如 `AGENTS.md` 或 `CLAUDE.md`：

```markdown
## Generating media with imgplug

Use the `imgplug` CLI to generate images, video, and speech.

- Always pass `--json -q`. Results are JSON on stdout; errors are JSON on stderr.
- Models are `provider:model`. List them with `imgplug models list --kind <image|video|speech> --json`,
  and read the flags a model accepts with `imgplug models show <provider:model> --json`.
- Use only the flags in the model's `supports`. Common ones: `--aspect 16:9`, `--size 2K`,
  `--resolution 720p`, `--duration 5`, `--ref <url-or-file>` (repeatable), `--first-frame`.
- Preview a request with `--dry-run`; it sends nothing and costs nothing.
- Add `-o <dir>` to save results; the JSON then lists local paths in `outputs[].file`.
- For video, pass `--no-wait`, then run `imgplug task wait <task> --json -q -o <dir>`.
  Exit code 8 means the task is still running: run `task wait` again.
- Exit code 2 means a flag or value was wrong and nothing was sent: fix it from `models show`.
- Exit code 9 after submitting means the request may have reached the provider. Do not
  resubmit; tell the user, since a second submit may be charged.
- If a provider is missing (`provider ... is not installed`) or has no key (exit code 3), ask
  the user to run `imgplug provider add <name>` and `imgplug provider login <name>` themselves.
  Never ask them to paste an API key into the chat.
```

完整的英文文档也提供了单文件版本：<https://vt-cli.lutaonan.com/llms.txt>。

## 查看可用的内容

```sh
imgplug provider list --json                   # installed providers and where their keys come from
imgplug models list --json                     # every model
imgplug models show <provider:model> --json    # the flags one model accepts
imgplug <command> --help                       # one command, as text
```

## 输出与错误

上面说明中提到的 JSON 结构和退出码，见[输出与退出码](output.md)。
