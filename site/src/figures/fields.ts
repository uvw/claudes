import { range } from "./svg.ts";

// The two large figures. The landing page draws them once at build time, for a browser without
// JavaScript, and again in the browser, where they meet the sessions' lines.

/** The empty circle between two computers. Every line stops at its edge, and carries on after it. */
export interface Hole {
  x: number;
  y: number;
  radius: number;
}

/** How far above and below the middle the line at `x` stops. */
export function holeAt(hole: Hole, x: number): number {
  return Math.max(25, Math.sqrt(Math.max(hole.radius ** 2 - (x - hole.x) ** 2, 0)));
}

/** A line's weight in pixels, heaviest above and below the circle's middle. */
export function weightAt(hole: Hole, x: number): number {
  const near = Math.max(0, 1 - Math.abs(x - hole.x) / (hole.radius * 1.9));
  return 1 + Math.round(4 * near ** 1.2);
}

export interface Ripples {
  x: number;
  y: number;
  /** Half the height of the band the rings show in. */
  half: number;
  reach: number;
  gap: number;
}

/** Rings around a point, cut to a band and at the page's left edge. */
export function ripples(o: Ripples, round: (value: number) => number): string {
  let d = "";
  const count = Math.floor(o.reach / o.gap);
  for (const r of range(count).map((i) => (i + 1) * o.gap)) {
    const h = Math.min(r, o.half);
    const c = Math.sqrt(r * r - h * h);
    const [top, bottom] = [round(o.y - h), round(o.y + h)];
    const [left, right] = [round(o.x - c), round(o.x + c)];
    const arc = `A${round(r)} ${round(r)} 0 0`;
    d += `M${right} ${top}${arc} 1 ${right} ${bottom}`;
    if (r <= o.x) {
      d += `${arc} 1 ${right} ${top}`;
      continue;
    }
    const edge = Math.min(Math.sqrt(r * r - o.x * o.x), h);
    if (edge >= h) continue;
    d += `M0 ${round(o.y + edge)}${arc} 0 ${left} ${bottom}`;
    d += `M0 ${round(o.y - edge)}${arc} 1 ${left} ${top}`;
  }
  return d;
}
