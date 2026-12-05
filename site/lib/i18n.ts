// Copy for the home and docs pages in each language.
export type Lang = "en" | "zh";

const ref = "https://vibetoken.cn/ref/1a64d03b-c1cd-40e4-ac6d-267f48426b76";
export const github = "https://github.com/djyde/vibetoken-cli";
export const site = "https://vt-cli.lutaonan.com";

export const installCommands = {
  unix: "curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash",
  windows: "irm https://vt-cli.lutaonan.com/install.ps1 | iex",
  go: "go install github.com/djyde/vibetoken-cli/cmd/imgplug@latest",
};

// Real runs of these prompts; the images in public/hero are their outputs.
// The ticks are the lines imgplug prints while it waits.
export const demoRuns = [
  { prompt: "a paper boat on a still lake at dawn, film grain", id: "88f86396a1c4", ticks: ["submitted image task 88f86396a1c4", "88f86396a1c4: succeeded after 9s"] },
  { prompt: "a ceramic teapot in a sunlit studio, minimal", id: "d36f9fa90e27", ticks: ["submitted image task d36f9fa90e27", "d36f9fa90e27: succeeded after 9s"] },
  { prompt: "a neon-lit Tokyo alley in the rain, cinematic", id: "fc9aec93b85d", ticks: ["submitted image task fc9aec93b85d", "fc9aec93b85d: succeeded after 12s"] },
];

// A shortened providers/grsai.toml.
export const pluginCode = `schema = 1
name = "grsai"
base_url = "https://grsaiapi.com"

[apis.generate]
submit = "POST /v1/api/generate"
poll = "GET /v1/api/result?id={{urlquery .RawID}}"
body = '''
{
  "model": {{json .Model}},
  "prompt": {{json .Prompt}},
  "aspectRatio": {{json .Aspect}},
  "imageSize": {{json .Size}},
}
'''

[apis.generate.result]
id = "id"
status = "status"
done = ["succeeded"]
failed = ["failed", "violation"]
outputs = "results[].url"

[[models]]
id = "nano-banana-2.1"
kind = "image"
api = "generate"
supports = { aspect = ["1:1", "16:9", "9:16"], size = ["1K", "2K", "4K"] }`;

const providerSlugs = ["vibetoken", "routerbase", "grsai", "laozhang"] as const;

export const langs = {
  en: {
    html: "en",
    home: "/",
    docsBase: "/docs/",
    other: "zh" as Lang,
    otherLabel: "中文",
    ref,
    meta: {
      title: "imgplug — A universal CLI for image, video, and audio",
      description: "A plugin-based CLI for generating images, video, and audio across any AI provider, via Claude Code, Codex, Cursor, or your terminal.",
    },
    nav: { docs: "Docs", plugins: "Providers", github: "GitHub", install: "Install" },
    footer: {
      tagline: "A universal CLI for image, video, and audio. Every provider is a plugin.",
      product: "Product",
      docs: "Docs",
      community: "Community",
      links: {
        install: "Install",
        providers: "Providers",
        llms: "llms.txt",
        quickstart: "Quickstart",
        commands: "Commands",
        agents: "Use with AI agents",
        troubleshooting: "Troubleshooting",
        writing: "Write a provider",
        reference: "Provider reference",
        issues: "Report an issue",
        releases: "Releases",
      },
    },
    hero: {
      title: "A universal CLI for image, video, and audio",
      description: "Generate images, video, and audio through any AI provider. Use it via Claude Code, Codex, or Cursor, or directly in your terminal.",
      primary: "Get started",
      alts: ["A paper boat on a still lake at dawn", "A ceramic teapot in a sunlit studio", "A neon-lit Tokyo alley in the rain"],
      diagram: { label: "Provider plugins feed one imgplug CLI, which makes images, video, and audio", providers: "Provider plugins", outputs: "Results", own: "your.toml", image: "Image", video: "Video", audio: "Audio" },
    },
    demo: {
      title: "Two ways to use it",
      description: "Ask your AI assistant in plain language, or run the command yourself.",
      terminalBody: "One command with consistent flags across providers. Output saves directly to disk.",
      chatBody: "Attach reference images and describe the result. Your assistant checks the model options and runs imgplug.",
      label: "Two ways to use imgplug",
      terminalTab: "In the terminal",
      chatTab: "With an AI assistant",
      chatBar: "Assistant",
      ask: "Thinking about buying this sofa. How would it look against the empty wall in my living room?",
      checking: "Checking model options",
      checked: "Checked model options",
      running: "Generating image",
      ran: "Generated image",
      editPrompt: "put the sofa from image 2 against the empty wall in image 1, same light and angle",
      reply: "Here it is against the empty wall. It fits between the plant and the corner, and the oak legs match the floor.",
      roomAlt: "A living room with an empty white wall",
      sofaAlt: "A grey boucle sofa with oak legs",
      resultAlt: "The same living room with the grey sofa against the wall",
    },
    caps: {
      title: "Everything you can make with imgplug",
      description: "Images, video, and speech from any provider, with one set of commands and flags.",
      docs: "View docs",
      items: [
        { title: "Text to image", tags: ["Aspect ratio", "Size", "Batch"], code: `imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 16:9 -o out/`, doc: "images" },
        { title: "Edit with reference images", tags: ["References", "Local files", "URLs"], code: `imgplug image -m grsai:nano-banana-2.1 "make it watercolor" --ref photo.jpg -o out/`, doc: "images" },
        { title: "Text to video", tags: ["Duration", "Resolution", "Audio"], code: `imgplug video -m vibetoken:bytedance/seedance-2-t2v "a cat playing piano" --duration 5 --audio`, doc: "video" },
        { title: "Frames to video", tags: ["First frame", "Last frame"], code: `imgplug video -m vibetoken:kuaishou/kling-v4-i2v "the flower blooms" --first-frame bud.png --last-frame flower.png`, doc: "video" },
        { title: "Speech", tags: ["Voices", "Speed", "Format"], code: `imgplug speech -m vibetoken:minimax/speech-2.8-hd "Welcome back." --voice English_Graceful_Lady -o hi.mp3`, doc: "speech" },
        { title: "Model discovery", tags: ["List", "Show", "Refresh"], code: `imgplug models show laozhang:MiniMax-H3`, doc: "models" },
        { title: "Checked before it's paid", tags: ["Validation", "Dry run"], code: `imgplug video -m laozhang:MiniMax-H3 "a cat" --resolution 1080p --dry-run`, doc: "models" },
        { title: "Long tasks that survive", tags: ["No wait", "Resume", "History"], code: `imgplug task wait 8a1c2e44b0f1 -o out/`, doc: "tasks" },
        { title: "Scripts, CI, and agents", tags: ["JSON", "Exit codes", "CI"], code: `imgplug image -m grsai:nano-banana-2.1 "a fox" -o out/ --json -q`, doc: "ci" },
      ],
    },
    plugins: {
      title: "Providers are plugins",
      description: "Each provider is one TOML file: where the API is, a template for the request, and where the answer is. No code to compile. Install an official one, or write one for the API you already use.",
      cards: [
        { slug: providerSlugs[0], name: "VibeToken", body: "Image, video, and speech models from many labs. Billed in CNY." },
        { slug: providerSlugs[1], name: "RouterBase", body: "VibeToken's international service. Billed in USD." },
        { slug: providerSlugs[2], name: "Grsai", body: "Nano Banana image models with fast mainland China access." },
        { slug: providerSlugs[3], name: "LaoZhang API", body: "Gemini, GPT Image, and MiniMax video in one account." },
      ],
      own: { slug: "your-provider", name: "Your provider", body: "Copy the request from its API docs into a template. OpenAI- and Gemini-compatible APIs need almost nothing." },
      write: "Write a plugin",
      use: "Using plugins",
      file: "grsai.toml",
    },
    install: {
      title: "Install imgplug",
      description: "A single binary for macOS, Windows, and Linux. Or let your AI assistant install it for you.",
      tabsLabel: "Platform",
      tabs: { unix: "macOS & Linux", windows: "Windows", go: "Go" },
      windowsNote: "Run in PowerShell.",
      docs: "Read the docs",
    },
    providersPage: {
      metaTitle: "Providers · imgplug",
      title: "Providers",
      description: "Each provider is a plugin that connects imgplug to one AI service. Install the ones you use; the commands stay the same for all of them.",
      install: "Install",
      website: "Website",
      key: "Get an API key",
      file: "Provider file",
      hosts: "Regional hosts",
      extends: "Extends",
      kindLabels: { image: "Image", video: "Video", speech: "Speech" },
      details: {
        vibetoken: { body: "Image, video, and speech models from many labs. Models and their parameters are read from the API. Billed in CNY.", kinds: ["image", "video", "speech"], website: "https://vibetoken.cn" },
        routerbase: { body: "VibeToken's international service: the same models with separate accounts, billed in USD.", kinds: ["image", "video", "speech"], website: "https://routerbase.com" },
        grsai: { body: "Nano Banana image models, with a mainland China host.", kinds: ["image"], website: "https://grsai.ai" },
        laozhang: { body: "Gemini, GPT Image, and MiniMax H3 video in one account, mostly through built-in protocols.", kinds: ["image", "video"], website: "https://docs.laozhang.ai" },
      } as Record<string, { body: string; kinds: string[]; website: string }>,
      write: {
        title: "Write your own provider",
        description: "Any API can be added with one TOML file. No code, nothing to compile.",
        steps: [
          { title: "Copy the request", body: "Paste the request from the vendor's API docs into a template and replace the values with imgplug's fields." },
          { title: "Point at the answer", body: "Say where the task id, status, and result files are in the response. Declare which flags each model accepts." },
          { title: "Check and share", body: "Preview the request with --dry-run, run one real generation, then share the file. Anyone can install it with provider add." },
        ],
        guide: "Writing a provider",
        reference: "Provider file reference",
        share: "Add it to the official list",
        shareAnchor: "share-it",
      },
    },
    agentInstall: {
      button: "Install with your assistant",
      title: "Install with your assistant",
      description: "Paste this prompt into Claude Code, Codex, or Cursor to install imgplug and configure your provider.",
      works: "Works with Claude Code, Codex, Cursor, and any assistant that can run commands.",
      copy: "Copy prompt",
    },
    sponsor: { label: "Sponsored by", description: "Your AI quotas on iPhone and Android" },
    docs: {
      title: "Docs",
      onThisPage: "On this page",
      backToTop: "Back to top",
      previous: "Previous",
      next: "Next",
      edit: "Edit this page on GitHub",
      groups: { start: "Getting started", concepts: "Concepts", guides: "Guides", plugins: "Plugins", commands: "Commands", resources: "Resources" },
    },
  },
  zh: {
    html: "zh-CN",
    home: "/zh/",
    docsBase: "/zh/docs/",
    other: "en" as Lang,
    otherLabel: "English",
    ref,
    meta: {
      title: "imgplug — 图像、视频、音频的通用 CLI",
      description: "插件化的图像、视频与音频生成 CLI，支持任意 AI provider，可通过 Claude Code、Codex、Cursor 或终端使用。",
    },
    nav: { docs: "文档", plugins: "Provider", github: "GitHub", install: "安装" },
    footer: {
      tagline: "图像、视频、音频的通用 CLI。每个 provider 都是一个插件。",
      product: "产品",
      docs: "文档",
      community: "社区",
      links: {
        install: "安装",
        providers: "Provider",
        llms: "llms.txt",
        quickstart: "快速开始",
        commands: "命令",
        agents: "配合 AI Agent 使用",
        troubleshooting: "故障排查",
        writing: "编写 provider",
        reference: "Provider 参考",
        issues: "反馈问题",
        releases: "版本发布",
      },
    },
    hero: {
      title: "图像、视频、音频的通用 CLI",
      description: "支持任意 AI provider，每家服务通过一个插件接入。可通过 Claude Code、Codex、Cursor 对话调用，也可以在终端直接使用。",
      primary: "开始使用",
      alts: ["黎明时静谧湖面上的纸船", "阳光下工作室里的陶瓷茶壶", "雨中霓虹闪烁的东京小巷"],
      diagram: { label: "多个 provider 插件接入同一个 imgplug CLI，生成图像、视频和音频", providers: "Provider 插件", outputs: "结果", own: "your.toml", image: "图像", video: "视频", audio: "音频" },
    },
    demo: {
      title: "两种使用方式",
      description: "通过 AI 助手自然语言调用，或者在终端里直接运行命令。",
      terminalBody: "跨 provider 统一的命令与参数，生成结果直接保存到本地。",
      chatBody: "附上参考图并说明需求，助手会自动确认模型参数、调用 imgplug 并返回结果。",
      label: "使用 imgplug 的两种方式",
      terminalTab: "在终端中使用",
      chatTab: "通过 AI 助手",
      chatBar: "助手",
      ask: "想买这张沙发，帮我看看摆在客厅那面空墙前是什么效果？",
      checking: "查看模型参数",
      checked: "已确认模型参数",
      running: "正在生成图片",
      ran: "已生成图片",
      editPrompt: "put the sofa from image 2 against the empty wall in image 1, same light and angle",
      reply: "已放到空墙前。尺寸刚好在绿植和墙角之间，橡木腿和地板色调一致。",
      roomAlt: "有一面空白墙的客厅",
      sofaAlt: "一张橡木腿的灰色羊羔绒沙发",
      resultAlt: "同一个客厅，灰色沙发靠墙摆放",
    },
    caps: {
      title: "用 imgplug 能做什么",
      description: "任意 provider 的图像、视频和语音，都用同一套命令和参数。",
      docs: "查看文档",
      items: [
        { title: "文生图", tags: ["比例", "尺寸", "批量"], code: `imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 16:9 -o out/`, doc: "images" },
        { title: "参考图编辑", tags: ["参考图", "本地文件", "URL"], code: `imgplug image -m grsai:nano-banana-2.1 "make it watercolor" --ref photo.jpg -o out/`, doc: "images" },
        { title: "文生视频", tags: ["时长", "分辨率", "音频"], code: `imgplug video -m vibetoken:bytedance/seedance-2-t2v "a cat playing piano" --duration 5 --audio`, doc: "video" },
        { title: "首尾帧生视频", tags: ["首帧", "尾帧"], code: `imgplug video -m vibetoken:kuaishou/kling-v4-i2v "the flower blooms" --first-frame bud.png --last-frame flower.png`, doc: "video" },
        { title: "语音合成", tags: ["音色", "语速", "格式"], code: `imgplug speech -m vibetoken:minimax/speech-2.8-hd "欢迎回来。" --voice "Chinese (Mandarin)_News_Anchor" -o hi.mp3`, doc: "speech" },
        { title: "查找模型", tags: ["列表", "详情", "刷新"], code: `imgplug models show laozhang:MiniMax-H3`, doc: "models" },
        { title: "付费前先检查", tags: ["校验", "试运行"], code: `imgplug video -m laozhang:MiniMax-H3 "a cat" --resolution 1080p --dry-run`, doc: "models" },
        { title: "长任务不会丢", tags: ["不等待", "续接", "历史"], code: `imgplug task wait 8a1c2e44b0f1 -o out/`, doc: "tasks" },
        { title: "脚本、CI 与 agent", tags: ["JSON", "退出码", "CI"], code: `imgplug image -m grsai:nano-banana-2.1 "a fox" -o out/ --json -q`, doc: "ci" },
      ],
    },
    plugins: {
      title: "provider 就是插件",
      description: "每个 provider 是一个 TOML 文件：写明接口地址、请求模板和结果位置，不用写代码，也不用编译。可以装官方插件，也可以给你正在用的接口写一个。",
      cards: [
        { slug: providerSlugs[0], name: "VibeToken", body: "聚合多家主流图像、视频与语音模型，人民币计费。" },
        { slug: providerSlugs[1], name: "RouterBase", body: "VibeToken 国际版，美元计费。" },
        { slug: providerSlugs[2], name: "Grsai", body: "Nano Banana 图像模型，国内访问稳定快速。" },
        { slug: providerSlugs[3], name: "老张 API", body: "同一账号支持 Gemini、GPT Image 与 MiniMax 视频。" },
      ],
      own: { slug: "your-provider", name: "你的 provider", body: "把接口文档里的请求示例填进模板即可。兼容 OpenAI 或 Gemini 的接口几乎不用写。" },
      write: "编写插件",
      use: "插件文档",
      file: "grsai.toml",
    },
    install: {
      title: "安装 imgplug",
      description: "macOS、Windows 和 Linux 上都是一个独立的可执行文件。也可以让 AI 助手帮你装。",
      tabsLabel: "平台",
      tabs: { unix: "macOS 与 Linux", windows: "Windows", go: "Go" },
      windowsNote: "在 PowerShell 中运行。",
      docs: "阅读文档",
    },
    providersPage: {
      metaTitle: "Provider · imgplug",
      title: "Provider",
      description: "每个 provider 是一个插件，把 imgplug 接到一家 AI 服务。装上你用的那几家，命令对所有 provider 都一样。",
      install: "安装",
      website: "官网",
      key: "获取 API key",
      file: "Provider 文件",
      hosts: "区域节点",
      extends: "继承自",
      kindLabels: { image: "图像", video: "视频", speech: "语音" },
      details: {
        vibetoken: { body: "聚合多家主流图像、视频与语音模型，模型列表和参数从接口读取。人民币计费。", kinds: ["image", "video", "speech"], website: "https://vibetoken.cn" },
        routerbase: { body: "VibeToken 国际版：模型相同，账号独立，美元计费。", kinds: ["image", "video", "speech"], website: "https://routerbase.com" },
        grsai: { body: "Nano Banana 图像模型，有国内节点。", kinds: ["image"], website: "https://grsai.ai" },
        laozhang: { body: "一个账号用 Gemini、GPT Image 和 MiniMax H3 视频，大多走内置协议。", kinds: ["image", "video"], website: "https://docs.laozhang.ai" },
      } as Record<string, { body: string; kinds: string[]; website: string }>,
      write: {
        title: "编写自己的 provider",
        description: "任何接口都能用一个 TOML 文件接入，不用写代码，也不用编译。",
        steps: [
          { title: "复制请求", body: "把厂商接口文档里的请求示例粘贴进模板，把取值换成 imgplug 的字段。" },
          { title: "指明结果位置", body: "写明 task id、状态和结果文件在响应的哪里，并声明每个模型接受哪些参数。" },
          { title: "检查并分享", body: "用 --dry-run 预览请求，跑一次真实生成，然后分享文件。任何人都能用 provider add 安装。" },
        ],
        guide: "编写 provider",
        reference: "Provider 文件参考",
        share: "加入官方列表",
        shareAnchor: "分享",
      },
    },
    agentInstall: {
      button: "让 AI 助手安装",
      title: "让 AI 助手安装",
      description: "将以下提示词粘贴给 Claude Code、Codex 或 Cursor，自动安装 imgplug 并完成 provider 配置。",
      works: "支持 Claude Code、Codex、Cursor 等可执行命令的 AI 助手。",
      copy: "复制提示词",
    },
    sponsor: { label: "赞助商", description: "在 iPhone 和 Android 上显示你的 AI 额度" },
    docs: {
      title: "文档",
      onThisPage: "本页内容",
      backToTop: "回到顶部",
      previous: "上一页",
      next: "下一页",
      edit: "在 GitHub 上编辑此页",
      groups: { start: "开始", concepts: "概念", guides: "指南", plugins: "插件", commands: "命令", resources: "资源" },
    },
  },
};

export type Copy = (typeof langs)["en"];
