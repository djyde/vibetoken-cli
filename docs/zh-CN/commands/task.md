# task

[English](../../commands/task.md)

查看、等待和列出记录在本机上的生成 task。

## 快速上手

```sh
imgplug task list
imgplug task wait 8a1c2e44b0f1 -o out/
```

## 子命令

- [get](#task-get)：显示一个 task
- [wait](#task-wait)：等待 task 完成
- [list](#task-list)：列出最近的 task

## task get

```sh
imgplug task get <task> [-o <out>]
```

显示一个 task。如果它还没完成，imgplug 会向 provider 查询一次当前状态。`-o` 保存它的结果。

## task wait

```sh
imgplug task wait <task> [-o <out>] [--timeout <duration>] [--poll-interval <duration>]
```

等到 task 完成，然后输出或保存结果。在用了 `--no-wait`、等待超时（退出码 8）或按了 Ctrl-C 之后使用。

| 参数 | 含义 |
| - | - |
| `-o`, `--out` | 把结果保存到这个目录；只有一个结果时，也可以是文件 |
| `--timeout` | 等待时长（默认 20m） |
| `--poll-interval` | 查询状态的间隔 |

## task list

```sh
imgplug task list [--limit <n>]
```

最近的 task，最新的在前。`--limit` 设置数量（默认 20；`0` 表示全部）。

## 另见

- [task 与结果](../tasks.md)
