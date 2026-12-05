// The prompt a person copies from the home page into their AI agent: install
// the CLI, add a provider and sign in, and save the usage instructions. Those
// instructions are the snippet in docs/ai-agents.md, read at build time so the
// docs stay the single source.
import fs from "node:fs";
import path from "node:path";
import { type Lang, langs, site } from "./i18n";

const repo = path.resolve(process.cwd(), "..");

function snippet(lang: Lang): string {
  const file = lang === "zh" ? "docs/zh-CN/ai-agents.md" : "docs/ai-agents.md";
  const match = fs.readFileSync(path.join(repo, file), "utf8").match(/```markdown\n([\s\S]*?)\n```/);
  if (!match) throw new Error(`no markdown snippet in ${file}`);
  return match[1];
}

export function agentPrompt(lang: Lang): string {
  const l = langs[lang];
  const docs = `${site}${l.docsBase}ai-agents/`;
  const providers = `${site}${l.docsBase}providers/`;
  if (lang === "zh") {
    return `帮我安装 imgplug CLI，之后你就能帮我用任意已安装的 provider 生成图像、视频和语音。

1. 按我的系统运行安装命令：
   - macOS 或 Linux：curl -fsSL ${site}/install.sh | bash
   - Windows（PowerShell）：irm ${site}/install.ps1 | iex
   然后运行 \`imgplug version\` 确认安装成功。如果找不到命令，就用安装脚本输出的完整路径。

2. 问我要用哪个 provider（官方插件：vibetoken、routerbase、grsai、laozhang，也可以是一个 .toml 文件或 URL），然后运行 \`imgplug provider add <name>\`。说明见 ${providers}

3. 登录。不要让我把 API key 粘贴到对话里。请让我在自己的终端里运行 \`imgplug provider login <name>\`。如果你运行在拿不到系统钥匙串的沙箱里，就让我设置环境变量 IMGPLUG_<NAME>_KEY（例如 IMGPLUG_VIBETOKEN_KEY）。完成后运行 \`imgplug provider list\` 确认 KEY 一列不是 none。

4. 把下面这段加到这个项目的 AGENTS.md 里（如果项目用的是 CLAUDE.md 就加到 CLAUDE.md，两个都没有就新建 AGENTS.md）：

\`\`\`markdown
${snippet(lang)}
\`\`\`

完整文档：${docs}`;
  }
  return `Install the imgplug CLI so you can generate images, video, and speech for me with any provider I install.

1. Install it with the command for my system:
   - macOS or Linux: curl -fsSL ${site}/install.sh | bash
   - Windows (PowerShell): irm ${site}/install.ps1 | iex
   Then run \`imgplug version\` to check that it works. If the command is not found, use the full path the installer printed.

2. Ask me which provider to use (official plugins: vibetoken, routerbase, grsai, laozhang; or a .toml file or URL), then run \`imgplug provider add <name>\`. See ${providers}

3. Sign in. Don't ask me to paste my API key into this chat. Ask me to run \`imgplug provider login <name>\` in my own terminal. If you run in a sandbox that can't reach my system keychain, ask me to set IMGPLUG_<NAME>_KEY instead, such as IMGPLUG_VIBETOKEN_KEY. Then run \`imgplug provider list\` and check that its KEY column is not none.

4. Add this to the project's AGENTS.md (or CLAUDE.md if that is what this project uses; create AGENTS.md if neither exists):

\`\`\`markdown
${snippet(lang)}
\`\`\`

Full docs: ${docs}`;
}
