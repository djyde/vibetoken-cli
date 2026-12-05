# Authentication

[中文](zh-CN/authentication.md)

Each provider has its own API key, from that vendor's dashboard. imgplug stores it in your system keychain and sends it only to that provider.

## Save a key

Install the provider first, then log in:

```sh
imgplug provider add vibetoken
imgplug provider login vibetoken
```

Paste the key at the hidden prompt. To pass it from a script, pipe it in:

```sh
echo "$KEY" | imgplug provider login vibetoken
```

The key goes into the system keychain: macOS Keychain, Windows Credential Manager, or Secret Service on Linux. Where there is no keychain, or with `--file`, it goes into the config file, readable only by you:

```sh
imgplug provider login vibetoken --file
```

## Where keys come from

For each request imgplug looks for the provider's key in this order:

1. `IMGPLUG_<NAME>_KEY`, such as `IMGPLUG_GRSAI_KEY`; for `my-vendor` it is `IMGPLUG_MY_VENDOR_KEY`.
2. The variable the plugin names in `auth.env`, if any. LaoZhang reads `LAOZHANG_API_KEY`.
3. The system keychain.
4. The config file.

`imgplug provider list` shows where each provider's key comes from:

```text
NAME         TITLE         BASE URL                 KEY
grsai        Grsai         https://grsaiapi.com     keyring
laozhang     LaoZhang API  https://api.laozhang.ai  env
vibetoken *  VibeToken     https://vibetoken.cn     keyring
```

## In CI

Set the environment variable from your CI secrets instead of logging in:

```sh
export IMGPLUG_VIBETOKEN_KEY="$VIBETOKEN_API_KEY"
imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a fox" -o out/
```

See [Scripts and CI](ci.md).

## With an AI assistant

Log in yourself, in your own terminal. Don't paste an API key into a chat with an assistant; the setup prompt on the home page tells the assistant to ask you to run `provider login` instead.

## Remove a key

```sh
imgplug provider logout vibetoken
```

`imgplug provider remove <name>` also deletes the key, along with the plugin.

## Errors

A missing or rejected key exits with code 3:

```text
error: no API key for vibetoken: run `imgplug provider login vibetoken` or set $IMGPLUG_VIBETOKEN_KEY
```
