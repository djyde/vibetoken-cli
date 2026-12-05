# Commands

[中文](../zh-CN/commands/overview.md)

Every imgplug command, grouped by what it does. `imgplug <command> --help` shows the same with examples.

## Command structure

```sh
imgplug <command> [subcommand] [arguments] [flags]
```

Global flags can go before or after the command:

```sh
imgplug --json image -m grsai:nano-banana-2.1 "a fox"
imgplug image -m grsai:nano-banana-2.1 "a fox" --json
```

## Command families

### Generate

- [image](image.md): generate images
- [video](video.md): generate a video
- [speech](speech.md): turn text into speech

### Manage

- [provider](provider.md): install providers and save their API keys
- [models](models.md): list models and what they support
- [task](task.md): check, wait for, and list tasks
- [balance](balance.md): show account balances

### Other

- `version`: print the version
- `completion <shell>`: print a shell completion script for bash, zsh, fish, or PowerShell

## Global flags

| Flag | Meaning |
| - | - |
| `--json` | Print results as JSON, and errors as JSON on stderr |
| `-q`, `--quiet` | Hide progress messages |
| `-v`, `--verbose` | Log each HTTP request to stderr |
| `--dry-run` | Print the request instead of sending it |
| `--provider-file <file>` | Use this provider file instead of the installed one with the same name; repeatable |
| `--http-timeout <duration>` | Timeout for one HTTP request (default 10m) |
| `--max-retries <n>` | Retries for rate limits and for requests that are safe to repeat (default 2) |

## Environment variables

| Variable | Meaning |
| - | - |
| `IMGPLUG_<NAME>_KEY` | API key for provider `<name>`; dashes become underscores |
| `IMGPLUG_CONFIG_DIR` | Keep config, providers, tasks, and cache in this directory |
| `IMGPLUG_VERSION`, `IMGPLUG_INSTALL_DIR`, `IMGPLUG_DOWNLOAD_URL` | Installer options; see [Installation](../installation.md) |

## Exit codes

0 ok, 1 error, 2 usage, 3 auth, 4 not found, 5 rate limited, 6 insufficient credits, 7 generation failed, 8 wait timed out, 9 network, 130 interrupted. See [Output and exit codes](../output.md#exit-codes).
