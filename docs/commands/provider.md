# provider

[中文](../zh-CN/commands/provider.md)

Install provider plugins, save their API keys, and choose between them.

## Quick start

```sh
imgplug provider add vibetoken
imgplug provider login vibetoken
imgplug provider list
```

## Subcommands

- [add](#provider-add): install or update a provider
- [list](#provider-list): list installed providers
- [login](#provider-login): save a provider's API key
- [logout](#provider-logout): delete a provider's saved key
- [default](#provider-default): use a provider when `-m` names only a model
- [host](#provider-host): show or pick a regional host
- [remove](#provider-remove): uninstall a provider

## provider add

```sh
imgplug provider add <name|file|url>
```

A bare name installs an official provider: `vibetoken`, `routerbase`, `grsai`, or `laozhang`. Otherwise pass a local `.toml` file or an `https://` URL. Adding a file whose `name` is already installed replaces it, which is how you update. A provider that extends another needs the parent installed too.

```sh
imgplug provider add ./my-provider.toml
imgplug provider add https://example.com/grsai.toml
```

## provider list

```sh
imgplug provider list
```

Shows each installed provider, its base URL, and where its key comes from (`env`, `keyring`, `file`, or `none`). `*` marks the default.

## provider login

```sh
imgplug provider login <name> [--file]
```

Reads the key from a hidden prompt, or from stdin when piped, and saves it in the system keychain. `--file` saves it in the config file instead. See [Authentication](../authentication.md).

## provider logout

```sh
imgplug provider logout <name>
```

Deletes the saved key from the keychain and the config file.

## provider default

```sh
imgplug provider default <name>
```

After this, `-m` can name a model of this provider without the `provider:` prefix. The first provider you add becomes the default.

## provider host

```sh
imgplug provider host <name>            # list hosts; * marks the current one
imgplug provider host <name> <host>     # pick one
imgplug provider host <name> default    # go back
```

For vendors with regional endpoints listed in the plugin's `[hosts]`.

## provider remove

```sh
imgplug provider remove <name>
```

Deletes the plugin file, its saved key, and its cached model list. Task records stay.
