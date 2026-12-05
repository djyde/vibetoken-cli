# 使用 provider

[English](../providers.md)

provider 是把 imgplug 连接到某一家厂商的插件。本页介绍如何安装 provider、保存 API key，以及在多个 provider 之间选择。想自己写一个，见[编写 provider](writing-providers.md)。

## 官方 provider

| 名称 | 厂商 | 说明 |
| - | - | - |
| `vibetoken` | [VibeToken](https://vibetoken.cn) | 图像、视频和语音。模型及其参数从 API 获取。以 CNY 计价。 |
| `routerbase` | [RouterBase](https://routerbase.com) | VibeToken 的国际版服务。模型相同，账号独立，以 USD 计价。需要同时安装 `vibetoken`。 |
| `grsai` | [Grsai](https://grsai.ai) | Nano Banana 图像模型。有中国大陆 host。 |
| `laozhang` | [LaoZhang API](https://docs.laozhang.ai) | Gemini、GPT Image、Muse 视频和 MiniMax H3。 |

它们随程序一起分发，但在你添加之前不会启用。

## 安装

```sh
imgplug provider add vibetoken                          # an official provider
imgplug provider add ./acme.toml                        # a file on disk
imgplug provider add https://example.com/acme.toml      # a URL
```

`add` 会检查文件，并把它复制到 providers 目录。添加一个 `name` 相同的文件会替换旧文件，更新 provider 也是这样做的。

一个 provider 可以继承另一个，比如 `routerbase` 继承 `vibetoken`。父 provider 也需要安装；`add` 会提醒你。

你添加的第一个 provider 会成为默认 provider。

## 保存 API key

```sh
imgplug provider login grsai
```

每个 provider 有自己的 API key。key 存在哪里、imgplug 按什么顺序查找，见[认证](authentication.md)。

## 查看已安装的 provider

```sh
$ imgplug provider list
NAME         TITLE         BASE URL                 KEY
grsai        Grsai         https://grsaiapi.com     keyring
laozhang     LaoZhang API  https://api.laozhang.ai  env
vibetoken *  VibeToken     https://vibetoken.cn     keyring
```

`*` 标记默认 provider。`KEY` 表示 key 的来源，没有则显示 `none`。

## 选择 provider

每个模型引用都要写明 provider：`-m grsai:nano-banana-2.1`。设置默认 provider 后就可以省略：

```sh
imgplug provider default vibetoken
imgplug image -m bytedance/seedream-5.0-flash "a fox"
```

## 区域 host

有些厂商提供不止一个接入地址。插件在 `[hosts]` 下列出它们；每个 provider 可以选一个：

```sh
$ imgplug provider host grsai
* default  https://grsaiapi.com
  cn       https://grsai.dakka.com.cn
$ imgplug provider host grsai cn
```

`imgplug provider host grsai default` 切换回默认地址。task 会记住它被发送到的 host。

## 模型列表

有些插件在文件中列出模型；另一些从厂商的 API 读取，并缓存一天。`imgplug models refresh` 可以更早看到新模型，见[模型与参数](models.md#模型列表从哪里来)。

## 不安装就试用 provider

`--provider-file` 为单条命令加载一个文件，替代已安装的同名 provider。配合 `--dry-run`，可以准确看到插件会发送什么：

```sh
imgplug --provider-file ./acme.toml image -m acme:pic-1 "a fox" --dry-run
```

## 移除

```sh
imgplug provider remove grsai
```

这会删除插件文件、它已保存的 key 和缓存的模型列表。task 记录会保留。

## 文件位置

| 内容 | 位置 |
| - | - |
| 已安装的 provider | `<config>/imgplug/providers/<name>.toml` |
| 配置（默认 provider、host、存在文件中的 key） | `<config>/imgplug/config.json` |
| task 记录 | `<config>/imgplug/tasks/` |
| 模型列表缓存 | `<cache>/imgplug/<name>/` |

`<config>` 在 macOS 上是 `~/Library/Application Support`，在 Linux 上是 `~/.config`，在 Windows 上是 `%AppData%`；`<cache>` 是对应的缓存目录。设置 `IMGPLUG_CONFIG_DIR` 可以把所有内容放到同一个目录中。
