# 认证

[English](../authentication.md)

每个 provider 有自己的 API key，从对应厂商的控制台获取。imgplug 把它存在系统钥匙串中，并且只发送给这个 provider。

## 保存 key

先安装 provider，再登录：

```sh
imgplug provider add vibetoken
imgplug provider login vibetoken
```

在隐藏输入的提示符中粘贴 key。在脚本中，可以用管道传入：

```sh
echo "$KEY" | imgplug provider login vibetoken
```

key 会存进系统钥匙串：macOS 钥匙串、Windows 凭据管理器，或 Linux 上的 Secret Service。没有钥匙串时，或者加了 `--file`，它会存进配置文件，只有你自己可读：

```sh
imgplug provider login vibetoken --file
```

## key 从哪里来

每次请求时，imgplug 按以下顺序查找 provider 的 key：

1. `IMGPLUG_<NAME>_KEY`，例如 `IMGPLUG_GRSAI_KEY`；`my-vendor` 则是 `IMGPLUG_MY_VENDOR_KEY`。
2. 插件在 `auth.env` 中指定的变量（如果有）。LaoZhang 读取 `LAOZHANG_API_KEY`。
3. 系统钥匙串。
4. 配置文件。

`imgplug provider list` 会显示每个 provider 的 key 来自哪里：

```text
NAME         TITLE         BASE URL                 KEY
grsai        Grsai         https://grsaiapi.com     keyring
laozhang     LaoZhang API  https://api.laozhang.ai  env
vibetoken *  VibeToken     https://vibetoken.cn     keyring
```

## 在 CI 中

不用登录，从 CI 的 secrets 设置环境变量即可：

```sh
export IMGPLUG_VIBETOKEN_KEY="$VIBETOKEN_API_KEY"
imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a fox" -o out/
```

见[脚本与 CI](ci.md)。

## 配合 AI 助手使用

请在你自己的终端里亲自登录。不要把 API key 粘贴到和助手的对话里；首页上的安装提示词会让助手请你自己运行 `provider login`。

## 删除 key

```sh
imgplug provider logout vibetoken
```

`imgplug provider remove <name>` 也会删除 key，连同插件一起。

## 错误

缺少 key 或 key 被拒绝时，退出码为 3：

```text
error: no API key for vibetoken: run `imgplug provider login vibetoken` or set $IMGPLUG_VIBETOKEN_KEY
```
