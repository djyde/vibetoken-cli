# models

[中文](../zh-CN/commands/models.md)

List the models of installed providers and the flags each one accepts.

## Quick start

```sh
imgplug models list --kind video
imgplug models show vibetoken:bytedance/seedance-2-t2v
```

## Subcommands

- [list](#models-list): list models
- [show](#models-show): show the flags a model accepts
- [refresh](#models-refresh): forget cached model lists

## models list

```sh
imgplug models list [--provider <name>] [--kind image|video|speech]
```

| Flag | Meaning |
| - | - |
| `--provider` | Only this provider |
| `--kind` | Only this kind: `image`, `video`, or `speech` |

## models show

```sh
imgplug models show <provider:model>
```

Prints the model's kind, the API it uses, and each flag it supports with its allowed values. See [Models and parameters](../models.md#what-a-model-accepts).

## models refresh

```sh
imgplug models refresh [provider]
```

Model lists and parameters read from a vendor's API are cached for a day. This clears the cache for one provider, or all of them.
