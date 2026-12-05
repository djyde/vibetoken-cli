# balance

[中文](../zh-CN/commands/balance.md)

Show the account balance at each provider.

## Quick start

```sh
imgplug balance
imgplug balance --provider vibetoken
```

## Usage

```sh
imgplug balance [--provider <name>]
```

| Flag | Meaning |
| - | - |
| `--provider` | Only this provider |

Lists every installed provider whose plugin declares a `[balance]` endpoint, in that provider's currency. Providers without one are skipped.
