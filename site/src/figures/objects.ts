import { type Line, paths, range, round } from "./svg.ts";

/** The middle of a pixel, where a one-pixel stroke is sharp. */
const pixel = (value: number): number => Math.floor(value) + 0.5;

function polyline(points: [number, number][]): string {
  return `M${points.map(([x, y]) => `${round(x)} ${round(y)}`).join("L")}`;
}

function ellipse(cx: number, cy: number, rx: number, ry = rx): string {
  const half = `a${round(rx)} ${round(ry)} 0 1 1 `;
  return `M${round(cx - rx)} ${round(cy)}${half}${round(2 * rx)} 0${half}${round(-2 * rx)} 0`;
}

/** An arc of less than a full turn, clockwise from one angle to another. */
function arc(cx: number, cy: number, r: number, from: number, to: number): string {
  const at = (angle: number) =>
    `${round(cx + r * Math.cos(angle))} ${round(cy + r * Math.sin(angle))}`;
  return `M${at(from)}A${round(r)} ${round(r)} 0 ${to - from > Math.PI ? 1 : 0} 1 ${at(to)}`;
}

/** Draws an object of `n` lines in a square `s` pixels wide. */
type LineObject = (s: number, n: number) => Line[];

/** One object for each command, each a rule that shows what the command does. */
const objects: Record<string, LineObject> = {
  /** Every line gives way around the pinned one, which never bends. */
  pin(s, n) {
    const count = n % 2 ? n : n + 1;
    const middle = (count - 1) / 2;
    const gap = s / (count + 5);
    let d = "";
    for (const i of range(count)) {
      if (i === middle) continue;
      const t = i - middle;
      const reach = Math.sign(t) * s * 0.2 * Math.exp(-Math.abs(t) / (count * 0.24));
      d += polyline(
        range(61).map((j) => {
          const x = (j / 60) * s;
          const u = (x - s / 2) / (s * 0.17);
          return [x, s / 2 + t * gap + reach * Math.exp(-u * u)];
        }),
      );
    }
    return [{ d }, { d: `M0 ${pixel(s / 2)}H${s}`, heavy: true, straight: true }];
  },

  /** Each ring breaks at the seam and carries on one ring out. The first half is old. */
  restart(s, n) {
    const step = s / 2 / (n + 0.5);
    const middle = s / 2;
    let before = "";
    let after = "";
    for (const i of range(n)) {
      const r = (i + 0.5) * step;
      before += arc(middle, middle - s * 0.02, r, Math.PI, 2 * Math.PI);
      after += arc(middle + step, middle + s * 0.02, r, 0, Math.PI);
    }
    return [{ d: before, old: true }, { d: after }];
  },

  /** A disc of lines, stopped along one band and carried on after it, later or elsewhere. */
  pause(s, n) {
    const step = Math.round(s / n);
    const middle = s / 2;
    const gap = s * 0.11;
    let d = "";
    for (let y = middle % step || step; y < s; y += step) {
      const half = Math.sqrt(Math.max(middle ** 2 - (y - middle) ** 2, 0));
      if (half <= gap) continue;
      d += `M${round(middle - half)} ${pixel(y)}H${round(middle - gap)}`;
      d += `M${round(middle + gap)} ${pixel(y)}H${round(middle + half)}`;
    }
    return [{ d, straight: true }];
  },

  /** A message lands on one point and spreads out in rings. */
  ping(s, n) {
    const y = s * 0.7;
    const d = range(n)
      .map((i) => (s / 2) * ((i + 1) / n) ** 1.35)
      .map((r) => ellipse(s / 2, y, r, r * 0.4))
      .join("");
    return [{ d }, { d: `M${pixel(s / 2)} 0V${round(y)}`, heavy: true, straight: true }];
  },

  /** One session at every step of its way. The latest step is the heavy one. */
  logs(s, n) {
    const r = s * 0.2;
    const last = n + 9;
    const at = (i: number) => {
      const t = i / last;
      const y = s / 2 + s * 0.29 * Math.cos(t * Math.PI * 1.5 + 0.35);
      return ellipse(r + 2 + (s - 2 * r - 4) * t, y, r);
    };
    return [{ d: range(last).map(at).join("") }, { d: at(last), heavy: true }];
  },

  /** Every session leaves one ring, an account, and lands on another. */
  hop(s, n) {
    const [rx, ry, middle] = [s * 0.46, s * 0.115, s / 2];
    const [top, bottom] = [ry + 1, s - ry - 1];
    const spokes = range(n * 2)
      .map((i) => (i / n) * Math.PI)
      .map((from) => {
        const to = from + Math.PI * 0.72;
        return polyline([
          [middle + rx * Math.cos(from), top + ry * Math.sin(from)],
          [middle + rx * Math.cos(to), bottom + ry * Math.sin(to)],
        ]);
      });
    return [
      { d: spokes.join("") + ellipse(middle, top, rx, ry) + ellipse(middle, bottom, rx, ry) },
    ];
  },

  /** The question spreads from a point until one line answers. */
  search(s, n) {
    const angle = Math.PI * 0.18;
    const answer = polyline([
      [0, s],
      [s * Math.cos(angle), s - s * Math.sin(angle)],
    ]);
    return [...(objects.question?.(s, n) ?? []), { d: answer, heavy: true }];
  },

  /** The question alone, which nothing answered. */
  question(s, n) {
    return [
      {
        d: range(n)
          .map((i) => arc(0, s, ((i + 1) / n) * s, -Math.PI / 2, 0))
          .join(""),
      },
    ];
  },

  /** The original stays. The copy lands at another angle. */
  mv(s, n) {
    const side = s * 0.72;
    const step = Math.round(side / n);
    const [cos, sin] = [Math.cos(Math.PI / 12), Math.sin(Math.PI / 12)];
    const center = s - (side * (cos + sin)) / 2;
    let original = "";
    let copy = "";
    for (let y = 0; y <= side; y += step) {
      original += `M0 ${pixel(y)}H${round(side)}`;
      const [h, v] = [side / 2, y - side / 2];
      copy += polyline([
        [center - h * cos - v * sin, center - h * sin + v * cos],
        [center + h * cos - v * sin, center + h * sin + v * cos],
      ]);
    }
    return [{ d: original, straight: true }, { d: copy }];
  },

  /** Every teammate's circle goes through one point. The heavy one is the lead's. */
  team(s, n) {
    const r = s / 4;
    const circle = (i: number) => {
      const angle = ((i / n) * 2 - 0.5) * Math.PI;
      return ellipse(s / 2 + r * Math.cos(angle), s / 2 + r * Math.sin(angle), r);
    };
    return [
      {
        d: range(n - 1)
          .map((i) => circle(i + 1))
          .join(""),
      },
      { d: circle(0), heavy: true },
    ];
  },

  /** Five switches, one for each server. Two are off. */
  mcp(s) {
    const [lines, space] = [4, 3];
    const step = s / (5 * lines + 4 * space);
    const [top, hinge] = [s * 0.3, s * 0.7];
    let closed = "";
    let open = "";
    for (const i of range(5)) {
      for (const j of range(lines)) {
        const x = pixel((i * (lines + space) + j + 0.5) * step);
        if (i % 2 === 0) {
          closed += `M${x} 0V${s}`;
          continue;
        }
        closed += `M${x} 0V${round(top)}M${x} ${round(hinge)}V${s}`;
        open += polyline([
          [x, hinge],
          [x + space * step, top + step],
        ]);
      }
    }
    return [{ d: closed, straight: true }, { d: open }];
  },

  /** Every third line goes to the same pile: remove, review, or keep. */
  triage(s, n) {
    const each = Math.round(n / 3);
    const [pile, gap] = [s * 0.22, s * 0.17];
    const d = range(each * 3)
      .map((i) => {
        const from = round(((i + 0.5) / (each * 3)) * s);
        const place = (Math.floor(i / 3) + 0.5) / each;
        const to = round((i % 3) * (pile + gap) + place * pile);
        return `M0 ${from}C${s / 2} ${from} ${s / 2} ${to} ${s} ${to}`;
      })
      .join("");
    return [{ d }];
  },

  /** Each square leans on the last one, and together the straight lines learn to turn. */
  skill(s, n) {
    let square: [number, number][] = [
      [0, 0],
      [s, 0],
      [s, s],
      [0, s],
    ];
    let d = "";
    for (const _ of range(n - 4)) {
      d += `${polyline(square)}Z`;
      square = square.map(([x, y], i) => {
        const [toX, toY] = square[(i + 1) % 4] ?? [x, y];
        return [x + (toX - x) * 0.085, y + (toY - y) * 0.085];
      });
    }
    return [{ d }];
  },

  /** Sessions with nothing in them thin out to dust. The rest run on. */
  gc(s, n) {
    const step = Math.round(s / n);
    const cell = s / 25;
    let dust = "";
    let kept = "";
    for (let y = step / 2, row = 0; y < s; y += step, row++) {
      if (row % 6 === 2) {
        kept += `M0 ${pixel(y)}H${s}`;
        continue;
      }
      const shift = (((row * 7) % 12) / 12) * cell;
      for (let x = 0; x < s; x += cell) {
        const length = cell * Math.max(1.02 - ((x + shift) / s) * 1.25, 0) ** 1.1;
        if (length <= 0.9 || x + shift >= s) continue;
        dust += x
          ? `M${round(x + shift)} ${pixel(y)}h${round(length)}`
          : `M0 ${pixel(y)}h${round(length + shift)}`;
      }
    }
    return [
      { d: dust, straight: true },
      { d: kept, straight: true },
    ];
  },
};

/** A command's object as an SVG, `size` pixels wide with room for its strokes. */
export function lineObject(name: string, size: number, count: number, className: string): string {
  const draw = objects[name];
  if (!draw) throw new Error(`There is no line object named ${name}`);
  const full = size + 4;
  return `<svg class="${className}" viewBox="-2 -2 ${full} ${full}" width="${full}" height="${full}" aria-hidden="true">${paths(draw(size, count))}</svg>`;
}
