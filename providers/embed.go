// Package providers holds the official provider files. The CLI does not load
// them by itself: `imgplug provider add <name>` copies one into the user's
// providers directory, the same way it installs a file from a path or URL.
package providers

import "embed"

// Files holds <name>.toml for each official provider.
//
//go:embed *.toml
var Files embed.FS
