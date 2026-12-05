# Contributing

[中文](CONTRIBUTING.zh-CN.md)

## Layout

```
cmd/imgplug/          entry point
internal/cli/         cobra command tree, output, and exit codes
internal/engine/      runs a provider: validation, submit, poll, results, catalog
internal/tmpl/        template rendering and response paths
internal/provider/    provider file parsing and extends
internal/protocols/   built-in protocols (OpenAI Images, Videos, Speech, Gemini)
internal/gen/         the fixed input and task types shared by everything
internal/httpx/       HTTP client: retries, dry runs, error decoding
internal/config/      config file, keychain, task records
providers/            official provider files, embedded in the binary
install.sh            the curl | bash installer
install.ps1           the irm | iex installer for Windows
site/                 vt-cli.lutaonan.com (Next.js, Cloudflare Workers)
```

The engine must not know any vendor. Vendor differences belong in provider files; an API format that many vendors copy and that templates cannot express may become a built-in protocol.

## Build and test

```sh
make build   # ./bin/imgplug
make test    # go vet + go test
```

Tests run against a made-up vendor and an in-memory keychain; they never call a real API. They also install every official provider file and render a request with it.

## Adding an official provider

Add `providers/<name>.toml`. Check its requests with `--dry-run` against the vendor's docs and run at least one real generation per kind of model. See [Writing a provider](docs/writing-providers.md).

## Release

```sh
git tag v0.2.0 && git push origin v0.2.0
```

GitHub Actions runs the tests, builds linux, darwin, and windows for amd64 and arm64 with GoReleaser, and publishes a GitHub Release.

Release archives have no version in their name (`imgplug_<os>_<arch>.tar.gz`) and `install.sh` and `install.ps1` rely on that, so change them together.

## Website

```sh
cd site
npm install
npm run dev       # Next.js dev server
npm run preview   # build, then run the Worker locally (serves the installers too)
npm run deploy    # build and deploy to Cloudflare; needs CLOUDFLARE_API_TOKEN
```

The doc pages (`/docs/…` and `/zh/docs/…`) are rendered at build time from `docs/**/*.md` and `docs/zh-CN/**/*.md` by `site/lib/docs.ts`, which also lists the sidebar order; edit the Markdown, not the generated HTML. A new page needs an entry there and a Chinese version. The Worker serves `/install.sh` and `/install.ps1` from the repository's scripts. Because the site reads `docs/` and the install scripts from the repository root, the Cloudflare Workers Builds watch paths must include everything (`*`) for both production and previews; a narrower path such as `site/*` skips builds for docs-only changes.
