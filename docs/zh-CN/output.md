# 输出与退出码

[English](../output.md)

无论哪个 provider 运行了 task，imgplug 的输出和退出码都一样。脚本和 agent 依赖的就是本页的内容。

## 文本与 JSON

| 输出流 | 不加 `--json` | 加 `--json` |
| - | - | - |
| stdout | 文本形式的结果 | 一个 JSON 值形式的结果 |
| stderr | 进度和错误 | 进度和 `{"error": {...}}` |

加 `-q` 可以关闭进度输出，加 `-v` 会把每个 HTTP 请求记录到 stderr。

## JSON 形式的 task

一个已完成、并用 `-o` 保存了结果的 task：

```json
{
  "id": "272c496cf2cc",
  "provider": "vibetoken",
  "model": "bytedance/seedream-5.0-flash",
  "kind": "image",
  "api": "generations",
  "remote_id": "5d3d823c-bc4e-4fb6-a3e0-5c754a2cc071",
  "status": "succeeded",
  "outputs": [{ "url": "https://…/0.jpg", "file": "out/272c496cf2cc.jpg" }],
  "cost": { "amount": 0.084, "currency": "CNY" },
  "created": "2026-12-04T14:20:56Z",
  "updated": "2026-12-04T14:21:22Z"
}
```

文件已保存时才有 `outputs[].file`，provider 返回费用时才有 `cost`，task 失败时才有 `error`。`status` 见 [task 与结果](tasks.md#状态)。

## JSON 形式的错误

```json
{"error": {"exit_code": 2, "message": "laozhang:MiniMax-H3: --resolution 1080p is not supported; use one of: 768p, 2k"}}
```

如果错误是 provider 返回的，`status` 中是 HTTP 状态码。task 失败时，整个 task 会放在 `task` 中一并返回。

## 退出码

| 退出码 | 含义 | 怎么处理 |
| - | - | - |
| 0 | 成功 | |
| 1 | 其他错误 | 阅读错误信息 |
| 2 | 命令、参数、取值、模型或 task 无效；没有发送任何请求 | 修正它；查看 `models show` |
| 3 | 缺少 API key 或 key 被拒绝 | `imgplug provider login <name>` |
| 4 | provider 表示找不到 | 检查模型或 task |
| 5 | 被限流，imgplug 自身的重试也已用完 | 稍等后重新运行；请求被拒绝了，不会扣费 |
| 6 | 余额不足 | 充值；重试没有用 |
| 7 | 生成失败 | 修改 prompt 或选项 |
| 8 | 等待超时 | task 仍在运行；运行 `task wait <task>` |
| 9 | 网络错误 | 提交前：重新运行。提交后：先检查再决定是否重新提交 |
| 130 | 被中断 | task 仍在运行；运行 `task wait <task>` |

## 重试与重复扣费

在安全的情况下，imgplug 会自动重试：每次轮询和模型列表读取、每个被限流的请求，以及向会对提交去重的 API 发起的提交（插件声明了 `idempotency`；VibeToken 和 RouterBase 都声明了）。`--max-retries` 设置重试次数（默认 2）。

对于其他 API，一次因网络失败的提交可能已经在 provider 那边启动了 task，再次提交会启动第二个 task 并再次计费。imgplug 从不重试这类提交；你的脚本在没有先确认之前，也不应该重试。
