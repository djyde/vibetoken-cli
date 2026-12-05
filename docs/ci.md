# Scripts and CI

[中文](zh-CN/ci.md)

imgplug runs without prompts when its key comes from the environment, prints JSON with `--json`, and exits with [stable codes](output.md#exit-codes), so it fits shell scripts and CI pipelines.

## Keys from the environment

Set `IMGPLUG_<NAME>_KEY` from your CI secrets; no login is needed:

```sh
export IMGPLUG_VIBETOKEN_KEY="$VIBETOKEN_API_KEY"
```

## Isolated config

`IMGPLUG_CONFIG_DIR` keeps providers, config, task records, and caches in one directory, so a job doesn't depend on, or change, the machine's own setup:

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

## Reading the result

```sh
result=$(imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a fox" -o out/ --json -q)
echo "$result" | jq -r '.outputs[].file'
```

## Handling failures

```sh
imgplug video -m vibetoken:bytedance/seedance-2-t2v "a cat" -o out/ --json -q --timeout 10m
case $? in
  0) echo "done" ;;
  8) echo "still rendering; collect it later with task wait" ;;
  6) echo "balance too low"; exit 1 ;;
  *) exit 1 ;;
esac
```

Don't wrap a submit in a blind retry loop: for providers without idempotent submits, a network error after submitting may already have started a paid task. See [Retries and double charges](output.md#retries-and-double-charges).

## Test without spending

`--dry-run` checks the flags and prints the request, and sends nothing. It needs no API key, and no network access for providers that list their models in the file:

```sh
imgplug image -m grsai:nano-banana-2.1 "a fox" --aspect 16:9 --dry-run
```
