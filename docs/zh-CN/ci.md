# 脚本与 CI

[English](../ci.md)

key 来自环境变量时，imgplug 运行时不会弹出任何提示；加 `--json` 输出 JSON；退出码也是[稳定的](output.md#退出码)。所以它很适合放进 shell 脚本和 CI 流水线。

## 从环境变量读取 key

从 CI 的 secrets 设置 `IMGPLUG_<NAME>_KEY`，不需要登录：

```sh
export IMGPLUG_VIBETOKEN_KEY="$VIBETOKEN_API_KEY"
```

## 隔离的配置

`IMGPLUG_CONFIG_DIR` 把 provider、配置、task 记录和缓存都放在一个目录里，这样任务既不依赖、也不会改动机器本身的配置：

```sh
export IMGPLUG_CONFIG_DIR="$RUNNER_TEMP/imgplug"
imgplug provider add vibetoken
```

## GitHub Actions

```yaml
- name: Generate cover image
  env:
    IMGPLUG_VIBETOKEN_KEY: ${{ secrets.VIBETOKEN_API_KEY }}
    IMGPLUG_CONFIG_DIR: ${{ runner.temp }}/imgplug
  run: |
    curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash
    export PATH="$HOME/.local/bin:$PATH"
    imgplug provider add vibetoken
    imgplug image -m vibetoken:bytedance/seedream-5.0-flash "$(cat cover-prompt.txt)" --aspect 16:9 -o assets/cover.jpg --json -q
```

## 读取结果

```sh
result=$(imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a fox" -o out/ --json -q)
echo "$result" | jq -r '.outputs[].file'
```

## 处理失败

```sh
imgplug video -m vibetoken:bytedance/seedance-2-t2v "a cat" -o out/ --json -q --timeout 10m
case $? in
  0) echo "done" ;;
  8) echo "still rendering; collect it later with task wait" ;;
  6) echo "balance too low"; exit 1 ;;
  *) exit 1 ;;
esac
```

不要把提交命令包在盲目重试的循环里：对于不支持幂等提交的 provider，提交之后出现的网络错误可能已经启动了一个付费的 task。见[重试与重复扣费](output.md#重试与重复扣费)。

## 不花钱地测试

`--dry-run` 会检查参数并打印请求，但不发送任何内容。它不需要 API key；对于在文件中列出模型的 provider，也不需要联网：

```sh
imgplug image -m grsai:nano-banana-2.1 "a fox" --aspect 16:9 --dry-run
```
