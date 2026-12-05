# task 与结果

[English](../tasks.md)

每次生成都是一个 task。imgplug 提交它、等待它、保存结果，并在本地留下记录，方便你以后回来查看。

## 等待

默认情况下，`image`、`video` 和 `speech` 会等到 task 完成，并把进度输出到 stderr：

```text
submitted image task 272c496cf2cc (remote id 5d3d823c-…)
272c496cf2cc: succeeded after 13s
```

`--timeout` 限制等待时长（默认 20 分钟），`--poll-interval` 设置查询间隔（默认取 provider 的设置；没有的话，图像 3 秒，视频 5 秒）。

## 先提交，稍后取结果

`--no-wait` 在提交后立即返回 task id：

```sh
imgplug video -m vibetoken:bytedance/seedance-2-t2v "a cat playing piano" --no-wait
imgplug task wait 8a1c2e44b0f1 -o out/
```

按 Ctrl-C、关闭终端或等待超时，都只会停止等待。task 仍在 provider 那边运行；`imgplug task wait <task>` 可以接着等。

## 保存结果

不加 `-o` 时，imgplug 输出结果的 URL。加上 `-o`：

- `-o out/` 把所有结果保存到 `out/`，文件名为 `<task>.<ext>`；有多个结果时为 `<task>-1.<ext>`、`<task>-2.<ext>`。
- `-o cat.png` 把唯一的结果保存到这个文件。

以数据而不是 URL 形式返回的结果，比如 Gemini 图像和语音，总是会被保存：保存到 `-o` 指定的位置，或当前目录。

结果链接通常几天后就会失效，想留下的请及时保存。

## task 记录

每个 task 都以一个短 id 记录在本地，包括它的 provider、模型、状态、结果和费用：

```sh
imgplug task list                 # 20 most recent; --limit 0 for all
imgplug task get 8a1c2e44b0f1     # one task; asks the provider if it isn't finished
imgplug task get 8a1c2e44b0f1 -o out/
```

task 会记住它被发送到的 host，所以更改 provider 的 host 不会丢失之前的 task。

## 状态

| 状态 | 含义 |
| - | - |
| `running` | 已提交，尚未完成 |
| `succeeded` | 已完成；结果在 `outputs` 中 |
| `failed` | provider 拒绝了它或生成失败；原因在 `error` 中 |

## 费用

provider 返回费用时，它会记在 task 中，单位是该 provider 的货币：

```text
cost:       0.084 CNY
```

`imgplug balance` 显示所有插件支持查询余额的 provider 的账户余额。
