# provider

[English](../../commands/provider.md)

安装 provider 插件，保存它们的 API key，并在它们之间选择。

## 快速上手

```sh
imgplug provider add vibetoken
imgplug provider login vibetoken
imgplug provider list
```

## 子命令

- [add](#provider-add)：安装或更新 provider
- [list](#provider-list)：列出已安装的 provider
- [login](#provider-login)：保存 provider 的 API key
- [logout](#provider-logout)：删除 provider 已保存的 key
- [default](#provider-default)：设置 `-m` 只写模型时使用的 provider
- [host](#provider-host)：查看或选择区域 host
- [remove](#provider-remove)：卸载 provider

## provider add

```sh
imgplug provider add <name|file|url>
```

只写名字时安装官方 provider：`vibetoken`、`routerbase`、`grsai` 或 `laozhang`。否则传入本地 `.toml` 文件或 `https://` URL。添加一个 `name` 已经安装过的文件会替换旧文件，更新 provider 也是这样做的。继承另一个 provider 的 provider，还需要安装它的父 provider。

```sh
imgplug provider add ./my-provider.toml
imgplug provider add https://example.com/grsai.toml
```

## provider list

```sh
imgplug provider list
```

显示每个已安装的 provider、它的 base URL，以及它的 key 来自哪里（`env`、`keyring`、`file` 或 `none`）。`*` 标记默认 provider。

## provider login

```sh
imgplug provider login <name> [--file]
```

从隐藏输入的提示符读取 key（通过管道传入时从 stdin 读取），并保存到系统钥匙串。`--file` 改为保存到配置文件。见[认证](../authentication.md)。

## provider logout

```sh
imgplug provider logout <name>
```

从钥匙串和配置文件中删除已保存的 key。

## provider default

```sh
imgplug provider default <name>
```

设置之后，`-m` 指定这个 provider 的模型时可以省略 `provider:` 前缀。你添加的第一个 provider 会成为默认 provider。

## provider host

```sh
imgplug provider host <name>            # list hosts; * marks the current one
imgplug provider host <name> <host>     # pick one
imgplug provider host <name> default    # go back
```

用于在插件的 `[hosts]` 中列出了区域接入地址的厂商。

## provider remove

```sh
imgplug provider remove <name>
```

删除插件文件、它已保存的 key 和缓存的模型列表。task 记录会保留。
