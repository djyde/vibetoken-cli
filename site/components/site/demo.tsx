"use client";

// Two scenes side by side, each playing its own loop while it is on screen:
//   terminal: a person runs the CLI, then opens the image it saved.
//   chat:     an AI agent gets two photos and calls the CLI with both as
//             reference images (--ref is repeatable).
// Phones show one scene at a time with a switcher. The first render is each
// scene's end state, and with reduced motion nothing plays.
import { Check, LoaderCircle, SquareTerminal } from "lucide-react";
import { useInView, useReducedMotion } from "motion/react";
import { useEffect, useRef, useState } from "react";
import SegmentedControl from "@/components/arc/segmented-control/segmented-control";
import { type Copy, demoRuns } from "@/lib/i18n";
import styles from "./demo.module.css";

type DemoCopy = Copy["demo"];
type Scene = "terminal" | "chat";

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));
const cmdFor = (prompt: string) => `imgplug image -m vibetoken:bytedance/seedream-5.0-flash "${prompt}" -o out`;

// Runs `play` while the element is on screen and motion is allowed. `play`
// gets a wait() that throws once the loop should stop.
function useLoop(play: (wait: (ms: number) => Promise<void>) => Promise<void>) {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref, { amount: 0.4 });
  const reduced = useReducedMotion();
  useEffect(() => {
    if (reduced || !inView) return;
    let stop = false;
    const wait = async (ms: number) => {
      await sleep(ms);
      if (stop) throw new Error("stopped");
    };
    play(wait).catch(() => {});
    return () => {
      stop = true;
    };
    // play is recreated every render; the loop only restarts on these.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [reduced, inView]);
  return ref;
}

export function Showcase({ copy, alts }: { copy: DemoCopy; alts: string[] }) {
  const [active, setActive] = useState<Scene>("chat");
  return (
    <div className={styles.showcase}>
      <SegmentedControl
        className={styles.switch}
        label={copy.label}
        value={active}
        onValueChange={(v) => setActive(v as Scene)}
        options={[
          { value: "chat", label: copy.chatTab },
          { value: "terminal", label: copy.terminalTab },
        ]}
      />
      <div className={styles.scenes}>
        <figure className={styles.scene} data-off={active !== "chat" ? "" : undefined}>
          <figcaption className={styles.caption}>
            <h3>{copy.chatTab}</h3>
            <p>{copy.chatBody}</p>
          </figcaption>
          <Chat copy={copy} />
        </figure>
        <figure className={styles.scene} data-off={active !== "terminal" ? "" : undefined}>
          <figcaption className={styles.caption}>
            <h3>{copy.terminalTab}</h3>
            <p>{copy.terminalBody}</p>
          </figcaption>
          <Terminal alts={alts} />
        </figure>
      </div>
    </div>
  );
}

function Terminal({ alts }: { alts: string[] }) {
  const [run, setRun] = useState(0);
  const [typed, setTyped] = useState(Infinity);
  const [tick, setTick] = useState(demoRuns[0].ticks.length - 1);
  const [opened, setOpened] = useState(true);
  const current = useRef(0);

  const ref = useLoop(async (wait) => {
    // Resume from the end state of whatever run is on screen.
    setTyped(Infinity);
    setTick(demoRuns[current.current].ticks.length - 1);
    setOpened(true);
    await wait(3000);
    for (;;) {
      const i = (current.current + 1) % demoRuns.length;
      const r = demoRuns[i];
      const cmd = cmdFor(r.prompt);
      current.current = i;
      setRun(i);
      setOpened(false);
      setTick(-1);
      for (let n = 0; n <= cmd.length; n++) {
        setTyped(n);
        await wait(n < 54 ? 12 : 34);
      }
      await wait(300);
      for (let t = 0; t < r.ticks.length; t++) {
        setTick(t);
        await wait(t === r.ticks.length - 1 ? 300 : 800);
      }
      await wait(700);
      setOpened(true);
      await wait(4200);
    }
  });

  const r = demoRuns[run];
  const cmd = cmdFor(r.prompt);
  const file = `out/${r.id}.jpg`;
  const done = typed >= cmd.length;
  const saved = tick === r.ticks.length - 1;
  return (
    <div className={styles.terminal} ref={ref}>
      <div className={styles.termBar}>
        <span className={styles.lights} aria-hidden="true">
          <i />
          <i />
          <i />
        </span>
        <span className={styles.termTitle}>~/shots — zsh</span>
      </div>
      <pre className={styles.termBody} aria-hidden="true">
        <span className={styles.ps1}>~/shots $ </span>
        {cmd.slice(0, typed)}
        {!done && <span className={styles.caret} />}
        {done && tick >= 0 && <span className={styles.dim}>{"\n" + r.ticks.slice(0, tick + 1).join("\n")}</span>}
        {saved && <span className={styles.dim}>{"\nsaved " + file}</span>}
        {saved && (
          <>
            {"\n"}
            <span className={styles.ps1}>~/shots $ </span>
            {opened ? `open ${file}` : <span className={styles.caret} />}
            {opened && (
              <>
                {"\n"}
                <span className={styles.ps1}>~/shots $ </span>
                <span className={styles.caret} />
              </>
            )}
          </>
        )}
      </pre>
      {opened && (
        <div className={styles.preview} key={r.id}>
          <div className={styles.previewBar}>
            <span className={styles.lights} aria-hidden="true">
              <i />
              <i />
              <i />
            </span>
            <span>{r.id}.jpg</span>
          </div>
          <img src={`/hero/${run + 1}.jpg`} width={720} height={720} alt={alts[run]} />
        </div>
      )}
    </div>
  );
}

// A finished call folds to one line once the agent moves on, so the whole
// exchange stays on screen.
function ToolCall({ label, command, output, running, status, folded }: { label: string; command: string; output?: string; running: boolean; status?: string; folded?: boolean }) {
  return (
    <div className={styles.tool}>
      <div className={styles.toolHead}>
        <SquareTerminal size={14} strokeWidth={1.75} aria-hidden="true" />
        {folded ? <code className={styles.toolLine}>{command.replace(/\\\n\s*/g, "")}</code> : <span>{label}</span>}
        <span className={styles.toolStatus}>
          {status}
          {running ? <LoaderCircle className={styles.spin} size={14} strokeWidth={1.75} aria-hidden="true" /> : <Check size={14} strokeWidth={1.75} aria-hidden="true" />}
        </span>
      </div>
      {!folded && <pre className={styles.toolCmd}>{command}</pre>}
      {!folded && output && <pre className={styles.toolOut}>{output}</pre>}
    </div>
  );
}

// Chat steps: 0 nothing, 1 user message, 2 models show call running, 3 done,
// 4 create call running, 5 done, 6 reply text, 7 result image.
const CHAT_END = 7;
const chatDelays = [400, 900, 900, 600, 0, 500, 700];

function Chat({ copy }: { copy: DemoCopy }) {
  const [step, setStep] = useState(CHAT_END);
  const [seconds, setSeconds] = useState(11);

  const ref = useLoop(async (wait) => {
    setStep(CHAT_END);
    await wait(2500);
    for (;;) {
      setStep(0);
      for (let s = 1; s <= CHAT_END; s++) {
        await wait(chatDelays[s - 1]);
        if (s === 5) {
          // The create call reports its time while it waits, like the CLI does.
          for (let t = 1; t <= 11; t++) {
            setSeconds(t);
            await wait(t < 11 ? 260 : 120);
          }
        }
        setStep(s);
      }
      await wait(5200);
    }
  });

  return (
    <div className={styles.chat} ref={ref}>
      <div className={styles.chatBar}>
        <span>{copy.chatBar}</span>
      </div>
      {/* Newest at the bottom; older messages scroll off the top. */}
      <div className={styles.thread}>
        {step >= 1 && (
          <div className={styles.user}>
            <div className={styles.attachments}>
              <img src="/demo/room.jpg" width={720} height={720} alt={copy.roomAlt} />
              <img src="/demo/sofa.jpg" width={720} height={720} alt={copy.sofaAlt} />
            </div>
            <p className={styles.bubble}>{copy.ask}</p>
          </div>
        )}
        {step >= 2 && (
          <ToolCall
            label={step < 3 ? copy.checking : copy.checked}
            command="imgplug models show vibetoken:bytedance/seedream-5.0-flash-edit"
            output={step >= 3 ? "--aspect  auto, 1:1, 4:3, 16:9, …\n--ref     up to 10 files" : undefined}
            running={step < 3}
            folded={step >= 4}
          />
        )}
        {step >= 4 && (
          <ToolCall
            label={step < 5 ? copy.running : copy.ran}
            command={`imgplug image -m vibetoken:bytedance/seedream-5.0-flash-edit \\\n  --ref living-room.jpg --ref sofa.jpg \\\n  "${copy.editPrompt}" -o out`}
            output={step >= 5 ? `succeeded after ${seconds}s\nsaved out/3c0e51d2a7f9.jpg` : undefined}
            running={step < 5}
            status={step < 5 ? `${seconds}s` : undefined}
            folded={step >= 6}
          />
        )}
        {step >= 6 && <p className={styles.reply}>{copy.reply}</p>}
        {step >= 7 && <img className={styles.result} src="/demo/room-sofa.jpg" width={720} height={720} alt={copy.resultAlt} />}
      </div>
    </div>
  );
}
