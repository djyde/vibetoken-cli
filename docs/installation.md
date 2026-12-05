# Installation

[中文](zh-CN/installation.md)

imgplug is a single binary with no runtime to install. It runs on macOS, Linux, and Windows, on x64 and ARM.

## macOS and Linux

```sh
curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash
```

The script picks the build for your system, checks its SHA-256, and installs `imgplug` into `~/.local/bin`. Run it again to upgrade.

| Variable | Effect |
| - | - |
| `IMGPLUG_VERSION` | Install a specific version, such as `v0.2.0` |
| `IMGPLUG_INSTALL_DIR` | Install into another directory |
| `IMGPLUG_DOWNLOAD_URL` | Download from a mirror |

```sh
IMGPLUG_INSTALL_DIR="$HOME/bin" curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash
```

## Windows

In PowerShell:

```powershell
irm https://vt-cli.lutaonan.com/install.ps1 | iex
```

It picks the build for your CPU, checks its SHA-256, installs it to `%LOCALAPPDATA%\Programs\imgplug`, and adds that folder to your `PATH`. The same `IMGPLUG_*` variables choose the version, folder, or mirror.

## Manual download

Download the archive for your system from [Releases](https://github.com/djyde/vibetoken-cli/releases) and put `imgplug` (or `imgplug.exe`) anywhere on your `PATH`.

## From source

With Go installed:

```sh
go install github.com/djyde/vibetoken-cli/cmd/imgplug@latest
```

## Verify the installation

```sh
imgplug version
```

If the shell cannot find `imgplug`, the install directory is not on your `PATH`; the installer prints the line to add to your shell profile.

## Uninstall

Delete the binary, then, to remove providers, keys saved in files, and task records, the config directory listed in [Using providers](providers.md#where-files-live). Keys saved in the system keychain are removed with `imgplug provider logout <name>` before you delete the binary.

## Next

- [Save a provider's key](authentication.md)
- [Run your first generation](quickstart.md)
