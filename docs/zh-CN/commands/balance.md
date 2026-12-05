# balance

[English](../../commands/balance.md)

显示每个 provider 的账户余额。

## 快速上手

```sh
imgplug balance
imgplug balance --provider vibetoken
```

## 用法

```sh
imgplug balance [--provider <name>]
```

| 参数 | 含义 |
| - | - |
| `--provider` | 只显示这个 provider |

列出所有插件声明了 `[balance]` 接口的已安装 provider，单位是该 provider 的货币。没有声明的 provider 会被跳过。
