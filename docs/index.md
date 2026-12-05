# imgplug docs

[中文](zh-CN/index.md)

imgplug is one command line for every image, video, and speech API. Each vendor is a provider plugin, so the commands, flags, and output stay the same whichever one you use.

## Quick start

Install the CLI:

```sh
curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash
```

Add a provider and save its API key:

```sh
imgplug provider add vibetoken
imgplug provider login vibetoken
```

Generate:

```sh
imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 1:1 -o out/
```

Windows and other options are in [Installation](installation.md). The full walkthrough is the [Quickstart](quickstart.md).
