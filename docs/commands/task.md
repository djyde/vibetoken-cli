# task

[中文](../zh-CN/commands/task.md)

Check, wait for, and list generation tasks recorded on this machine.

## Quick start

```sh
imgplug task list
imgplug task wait 8a1c2e44b0f1 -o out/
```

## Subcommands

- [get](#task-get): show a task
- [wait](#task-wait): wait for a task to finish
- [list](#task-list): list recent tasks

## task get

```sh
imgplug task get <task> [-o <out>]
```

Shows a task. If it isn't finished, imgplug asks the provider once for its current status. `-o` saves its results.

## task wait

```sh
imgplug task wait <task> [-o <out>] [--timeout <duration>] [--poll-interval <duration>]
```

Waits until the task finishes, then prints or saves its results. Use it after `--no-wait`, a timeout (exit code 8), or Ctrl-C.

| Flag | Meaning |
| - | - |
| `-o`, `--out` | Save results into this directory, or to this file when there is one result |
| `--timeout` | How long to wait (default 20m) |
| `--poll-interval` | Time between status checks |

## task list

```sh
imgplug task list [--limit <n>]
```

Recent tasks, newest first. `--limit` sets how many (default 20; `0` for all).

## See also

- [Tasks and results](../tasks.md)
