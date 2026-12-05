# 模型与参数

[English](../models.md)

每个模型都属于一个 provider，并声明它接受哪些参数。imgplug 在发送任何请求之前，都会按这份声明检查你的命令。

## 指定模型

模型总是写成 `provider:model`：

```sh
imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a fox"
imgplug image -m grsai:nano-banana-2.1 "a fox"
```

model 部分是厂商自己的 id。运行 `imgplug provider default <name>` 之后，`-m` 可以只写模型：

```sh
imgplug provider default vibetoken
imgplug image -m bytedance/seedream-5.0-flash "a fox"
```

## 查找模型

```sh
imgplug models list                                   # every installed provider
imgplug models list --provider grsai --kind image     # one provider, one kind
```

类型有 `image`、`video` 和 `speech`。

## 模型接受哪些参数

```sh
imgplug models show vibetoken:bytedance/seedance-2-t2v
```

```text
model:  vibetoken:bytedance/seedance-2-t2v
kind:   video
api:    generations

FLAG          VALUES
--aspect      adaptive, 21:9, 16:9, 4:3, 1:1, 3:4, 9:16
--audio       any
--duration    4 to 15
--resolution  480p, 720p, 1080p
```

这个模型只能用列出的参数。`any` 表示任何类型正确的值；`4 to 15` 这样的范围包含两端。

## 发送前检查

模型没有列出的参数，或者不在取值列表中的值，会立即报错，退出码为 2，不会发送请求，也不会扣费：

```text
$ imgplug video -m laozhang:MiniMax-H3 "a cat" --resolution 1080p
error: laozhang:MiniMax-H3: --resolution 1080p is not supported; use one of: 768p, 2k
```

取值匹配不区分大小写。如果模型的写法不同，比如 `720P`，你仍然写 `720p`；imgplug 会按模型的写法发送。

## 模型列表从哪里来

插件要么在文件中列出模型，要么从厂商的 API 读取。VibeToken 插件会在第一次需要时，从 API 读取模型列表和每个模型的参数 schema。

从 API 读取的列表和参数会缓存一天。想更早看到新模型：

```sh
imgplug models refresh            # every provider
imgplug models refresh vibetoken
```
