// The hero visual: provider plugins on the left flow into one imgplug CLI,
// which produces images, video, and audio on the right. Pure CSS and SVG.
import { FileCode, Play } from "lucide-react";
import type { Copy } from "@/lib/i18n";
import styles from "./hero-diagram.module.css";

const providers = ["vibetoken", "routerbase", "grsai", "laozhang"];

const commands = [
  ["image", "-m grsai:nano-banana-2.1"],
  ["video", "-m laozhang:MiniMax-H3"],
  ["speech", "-m vibetoken:minimax/speech-2.8-hd"],
];

// Curves from evenly spaced rows on one side to the middle of the other.
// The SVG stretches to the row's height; strokes keep their width.
function Lines({ count, from }: { count: number; from: "left" | "right" }) {
  return (
    <svg className={styles.lines} viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
      {Array.from({ length: count }, (_, i) => {
        const y = ((2 * i + 1) / (2 * count)) * 100;
        const d = from === "left" ? `M0 ${y} C 55 ${y}, 45 50, 100 50` : `M0 50 C 55 50, 45 ${y}, 100 ${y}`;
        return (
          <g key={i}>
            <path d={d} className={styles.track} vectorEffect="non-scaling-stroke" />
            <path d={d} className={styles.flow} vectorEffect="non-scaling-stroke" style={{ animationDelay: `${i * -0.35}s` }} />
          </g>
        );
      })}
    </svg>
  );
}

export function HeroDiagram({ copy, alts }: { copy: Copy["hero"]["diagram"]; alts: string[] }) {
  return (
    <figure className={styles.diagram} aria-label={copy.label}>
      <div className={styles.column}>
        <p className={styles.heading}>{copy.providers}</p>
        <ul className={styles.providers}>
          {providers.map((p) => (
            <li key={p} className={styles.provider}>
              <FileCode size={14} strokeWidth={1.75} aria-hidden="true" />
              <span>{p}.toml</span>
            </li>
          ))}
          <li className={styles.provider} data-own="">
            <FileCode size={14} strokeWidth={1.75} aria-hidden="true" />
            <span>{copy.own}</span>
          </li>
        </ul>
      </div>

      <Lines count={5} from="left" />

      <div className={styles.cli}>
        <div className={styles.cliBar}>
          <span className={styles.cliMark}>&gt;_</span> imgplug
        </div>
        <div className={styles.cliBody}>
          {commands.map(([cmd, args]) => (
            <code key={cmd} className={styles.cliLine}>
              <span className={styles.cliCmd}>{cmd}</span> {args}
            </code>
          ))}
        </div>
      </div>

      <Lines count={3} from="right" />

      <div className={styles.column}>
        <p className={styles.heading}>{copy.outputs}</p>
        <ul className={styles.outputs}>
          <li className={styles.output}>
            <img className={styles.thumb} src="/hero/1.jpg" alt={alts[0]} width={64} height={64} />
            <span className={styles.outputText}>
              <span className={styles.outputKind}>{copy.image}</span>
              <span className={styles.outputFile}>boat.jpg</span>
            </span>
          </li>
          <li className={styles.output}>
            <span className={styles.thumbWrap}>
              <img className={styles.thumb} src="/hero/3.jpg" alt={alts[2]} width={64} height={64} />
              <span className={styles.play}>
                <Play size={14} strokeWidth={2} fill="currentColor" aria-hidden="true" />
              </span>
            </span>
            <span className={styles.outputText}>
              <span className={styles.outputKind}>{copy.video}</span>
              <span className={styles.outputFile}>alley.mp4 · 6s</span>
            </span>
          </li>
          <li className={styles.output}>
            <span className={styles.wave} aria-hidden="true">
              {Array.from({ length: 9 }, (_, i) => (
                <span key={i} style={{ animationDelay: `${i * -0.13}s` }} />
              ))}
            </span>
            <span className={styles.outputText}>
              <span className={styles.outputKind}>{copy.audio}</span>
              <span className={styles.outputFile}>hello.mp3</span>
            </span>
          </li>
        </ul>
      </div>
    </figure>
  );
}
