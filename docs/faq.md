# FAQ

[中文](zh-CN/faq.md)

Short answers to common questions.

## What is a provider?

A plugin that connects imgplug to one vendor's API. It is a single TOML file that says where the API is, how to build the request, and where the answer is. See [How it works](how-it-works.md).

## Which services are supported?

The official providers are VibeToken, RouterBase, Grsai, and LaoZhang API. Any other API can be added with a provider file; see [Writing a provider](writing-providers.md).

## Do I need to know how to code?

No. Install imgplug with the setup prompt for your AI assistant, then ask the assistant for what you want. Writing a new provider needs only an API's docs and a text editor, no programming.

## Is imgplug free?

Yes, imgplug is free, and its source is on [GitHub](https://github.com/djyde/vibetoken-cli). You pay each vendor for what you generate, at their prices, from your own account.

## Where are my API keys stored?

In the system keychain (macOS Keychain, Windows Credential Manager, Secret Service on Linux), one entry per provider, or in an environment variable you set. They are sent only to that provider. See [Authentication](authentication.md).

## Does it work with Claude Code, Codex, or Cursor?

Yes, and with any assistant that can run terminal commands. See [AI agents](ai-agents.md).

## How do I switch to another vendor?

Install its provider, log in, and change `-m`. Your flags and scripts stay the same, as long as the new model supports the flags you use; `imgplug models show` tells you.

## Will a failed command still charge me?

A command rejected by imgplug's checks (exit code 2) sends nothing. A task the vendor runs and fails may be billed by that vendor's rules. imgplug never resubmits a request that could start a second paid task; see [Retries and double charges](output.md#retries-and-double-charges).

## Can I use VibeToken and RouterBase together?

Yes. Each provider has its own key, so you can install both and pick one per command with `-m vibetoken:…` or `-m routerbase:…`.

## Does it support 3D or music?

Not yet. imgplug generates images, video, and speech.
