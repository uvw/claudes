import { type Line, range } from "./svg.ts";

export interface Sheet {
  /** How many sessions, and which of them are pinned, by index from the front. */
  count: number;
  pinned: number[];
  /** The baseline of the front session, and how far a restart lifts it. */
  y: number;
  rise: number;
  left: number;
  right: number;
  /** Where, along the front session, each thing happens. */
  update: number;
  restart: number;
  pause?: number;
  resume?: number;
  /** The distance between two restarts, on top of the depth. */
  step?: number;
  /** The extra distance between two batches of restarts. */
  batchGap: number;
}

/** Each session sits this far right of and above the one in front of it. */
const DEPTH = { x: 4, y: 10 };
/** The width of the break a restart leaves. */
const BREAK = 25;
/** claudes restarts this many sessions at a time, unless --parallel says otherwise. */
const PARALLEL = 4;

/**
 * Draws sessions as lines in three axes, one for each stroke of the
 * box-drawing characters: `─` is time, `╱` is one session behind the next, and
 * `│` is the Claude Code version. An update turns the lines old, a restart
 * breaks each one and joins it again on the new version, a pause leaves a gap,
 * and a pinned session never bends.
 */
export function sheet(o: Sheet): Line[] {
  let old = "";
  let current = "";
  for (const i of range(o.count)) {
    const y = o.y - i * DEPTH.y + 0.5;
    const shift = i * DEPTH.x;
    current += `M${o.left} ${y}H${o.update + shift}`;
    old += `M${o.update + shift} ${y}H`;
    if (o.pinned.includes(i)) {
      old += o.right;
      continue;
    }
    const x = o.restart + shift + i * (o.step ?? 2) + Math.floor(i / PARALLEL) * o.batchGap + 0.5;
    const top = y - o.rise;
    const middle = Math.round((y + top) / 2);
    old += `${x}V${middle + BREAK / 2}`;
    current += `M${x} ${middle - BREAK / 2}V${top}H`;
    if (o.pause !== undefined && o.resume !== undefined) {
      current += `${o.pause + shift}M${o.resume + shift} ${top}H`;
    }
    current += o.right;
  }
  return [
    { d: old, old: true, straight: true },
    { d: current, straight: true },
  ];
}

/** The hero's sheet for a page this wide. Past 1440 pixels its events spread out with the page. */
export function heroSheet(width: number): Required<Sheet> {
  const wide = Math.max(1, width / 1440);
  const at = (x: number) => Math.round(x * wide);
  return {
    count: 28,
    pinned: [9, 18],
    y: 825,
    rise: 325,
    left: -80,
    right: 5200,
    update: at(240),
    restart: at(560),
    pause: at(920),
    resume: at(1100),
    step: at(2 * wide),
    batchGap: at(8 * wide),
  };
}
