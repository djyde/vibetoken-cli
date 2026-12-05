# 参与贡献

[English](CONTRIBUTING.md)

## 目录结构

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

引擎不能知道任何具体厂商。厂商之间的差异放在 provider 文件里；如果某种 API 格式被很多厂商照搬，而模板又表达不了，可以考虑把它做成内置协议。

## 构建和测试

```sh
make build   # ./bin/imgplug
make test    # go vet + go test
```

测试使用一个虚构的厂商和内存中的钥匙串，从不调用真实 API。测试还会安装每个官方 provider 文件，并用它渲染一次请求。

## 添加官方 provider

新增 `providers/<name>.toml`。用 `--dry-run` 对照厂商文档检查它的请求，并且每类模型至少真实生成一次。参见[编写 provider](docs/zh-CN/writing-providers.md)。

## 发布

```sh
git tag v0.2.0 && git push origin v0.2.0
```

GitHub Actions 会运行测试，用 GoReleaser 构建 linux、darwin 和 windows 的 amd64 与 arm64 版本，并发布一个 GitHub Release。

发布包的文件名里不带版本号（`imgplug_<os>_<arch>.tar.gz`），`install.sh` 和 `install.ps1` 依赖这一点，所以要改就一起改。

## 网站

```sh
cd site
npm install
npm run dev       # Next.js dev server
npm run preview   # build, then run the Worker locally (serves the installers too)
npm run deploy    # build and deploy to Cloudflare; needs CLOUDFLARE_API_TOKEN
```

文档页面（`/docs/…` 和 `/zh/docs/…`）由 `site/lib/docs.ts` 在构建时从 `docs/**/*.md` 和 `docs/zh-CN/**/*.md` 渲染生成，侧边栏顺序也在这个文件里；请修改 Markdown，而不是生成的 HTML。新增页面要在那里加一项，并写好中文版。Worker 直接从仓库中的脚本提供 `/install.sh` 和 `/install.ps1`。站点会从仓库根目录读取 `docs/` 和安装脚本，所以 Cloudflare Workers Builds 的构建监视路径在生产和预览上都要包含全部文件（`*`）；如果写成 `site/*` 这样更窄的路径，只改文档的提交就不会触发构建。
