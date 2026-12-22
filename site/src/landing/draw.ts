import { heroSheet, sheet } from "../figures/sheet.ts";
import { type Hole, holeAt, ripples, weightAt } from "../figures/fields.ts";
import { Pixels, round } from "./pixels.ts";

// Draws what depends on the page's layout. Each session in "claudes ls" is one line: it leaves its
// row, runs down the page, stops at the reboot, and ends in the footer.

const SVG = "http://www.w3.org/2000/svg";
const ORDER = ["docs", "api-refactor", "flaky-tests", "release-notes"];
const RESTARTED = ["docs", "api-refactor"];
const CURRENT = "flaky-tests";

function one<T extends Element = HTMLElement>(selector: string): T {
  const found = document.querySelector<T>(selector);
  if (!found) throw new Error(`The page has no ${selector}`);
  return found;
}

/** Redraws the straight strokes of the figures in the HTML. At a scale of 100% nothing moves. */
function sharpen(pixels: Pixels) {
  for (const path of document.querySelectorAll<SVGPathElement>("path.straight")) {
    const svg = path.ownerSVGElement;
    if (!svg) continue;
    const box = svg.getBoundingClientRect();
    const view = svg.viewBox.baseVal;
    // A hidden figure, or one scaled to fit a narrow screen.
    if (!box.width || (view.width && Math.abs(box.width - view.width) > 0.5)) continue;
    const left = box.left + window.scrollX - view.x;
    const top = box.top + window.scrollY - view.y;
    const width = path.classList.contains("heavy") ? 3 : pixels.thin;
    const across = (value: number) => round(pixels.snap(value + left, width) - left);
    const down = (value: number) => round(pixels.snap(value + top, width) - top);
    path.dataset.d ??= path.getAttribute("d") ?? "";
    let x = 0;
    path.setAttribute(
      "d",
      path.dataset.d.replace(
        /([MHVh])(-?[\d.]+)(?: (-?[\d.]+))?/g,
        (_, command: string, first: string, second: string | undefined) => {
          if (command === "V") return `V${down(Number(first))}`;
          x = command === "h" ? x + Number(first) : Number(first);
          return command === "M" ? `M${across(x)} ${down(Number(second))}` : `H${across(x)}`;
        },
      ),
    );
  }
}

/** Spreads the hero's sheet over a wide window. */
function spread(width: number) {
  const hero = heroSheet(width);
  const figure = one<SVGElement>(".sheet.wide");
  const lines = sheet(hero);
  figure.querySelectorAll("path").forEach((path, i) => {
    path.dataset.d = lines[i]?.d ?? "";
    path.setAttribute("d", path.dataset.d);
  });
  for (const label of figure.querySelectorAll<SVGTextElement>("text")) {
    const event = label.dataset.event as "update" | "restart" | "pause" | "resume";
    label.setAttribute("x", String(hero[event]));
  }
}

function draw() {
  const width = document.documentElement.clientWidth;
  spread(width);
  // Past 1440 pixels the figures grow with the page, up to about a screen's height.
  const grow = Math.max(1, width / 1440);
  const cells = (height: number) => `${Math.round((height * Math.min(grow, 1.4)) / 50) * 50}px`;
  one(".field").style.height = grow > 1 ? cells(850) : "";
  one(".waves").style.height = grow > 1 ? cells(750) : "";
  const wide = width >= 1400;
  const pixels = new Pixels();
  const snap = pixels.snap.bind(pixels);
  const root = document.documentElement.style;
  root.setProperty("--thin", `${round(pixels.thin)}px`);
  root.setProperty("--heavy", `${pixels.whole(3)}px`);
  sharpen(pixels);

  const boxOf = (element: Element) => {
    const { left, right, top, height } = element.getBoundingClientRect();
    return { left, right, top: top + window.scrollY, height };
  };
  /** Just past the end of a piece of text, or the edge of the box that scrolls it. */
  const endOf = (selector: string) => {
    const element = one(selector);
    const box = boxOf(element);
    const edge = boxOf(element.closest("pre") ?? document.body).right + (wide ? 10 : 4);
    return { x: round(Math.min(box.right + 10, edge)), y: snap(box.top + 12.5) };
  };

  const pitch = wide ? 50 : 10;
  const radius = pitch;
  const last = Math.min(
    Math.floor((width - pitch) / 10) * 10 - 4.5,
    Math.round(139 * grow) * 10 - 4.5,
  );
  const column = (i: number) => snap(last - (ORDER.length - 1 - i) * pitch);

  const paths: SVGPathElement[] = [];
  const add = (d: string, className = "", weight?: number) => {
    const path = document.createElementNS(SVG, "path");
    path.setAttribute("d", d);
    if (className) path.setAttribute("class", className);
    if (weight) path.style.strokeWidth = `${weight}px`;
    paths.push(path);
  };
  const turnDown = (x: number, y: number, r: number) => `H${x - r}A${r} ${r} 0 0 1 ${x} ${y + r}`;
  const turnBack = (x: number, y: number, r: number, to: number) =>
    `V${y - r}A${r} ${r} 0 0 1 ${x - r} ${y}H${to}`;

  // The reboot: every line stops at the edge of one circle, and carries on below it.
  const field = boxOf(one(".field"));
  const hole: Hole = {
    x: wide ? Math.round(56 * grow) * 10 + 0.5 : width / 2,
    y: field.top + field.height / 2,
    radius: Math.min(field.height * 0.4, width * 0.38),
  };
  const label = one(".field > span");
  label.style.left = `${hole.x - 40}px`;
  label.style.top = `${field.height / 2 - 12.5}px`;
  const columns = ORDER.map((_, i) => column(i));
  const weights = new Map<number, string>();
  for (let x = last - Math.ceil(last / 10) * 10; x < width; x += 10) {
    if (columns.some((taken) => Math.abs(taken - x) < 2)) continue;
    const weight = wide || x < (columns[0] ?? 0) ? weightAt(hole, x) : 1;
    const at = snap(x, weight === 1 ? pixels.thin : weight);
    const gap = snap(holeAt(hole, x), 0);
    const line = `M${at} ${field.top}V${round(hole.y - gap)}M${at} ${round(hole.y + gap)}V${field.top + field.height}`;
    weights.set(weight, (weights.get(weight) ?? "") + line);
  }
  for (const [weight, d] of weights) add(d, "", weight > 1 ? pixels.whole(weight) : undefined);

  // The four sessions.
  ORDER.forEach((session, i) => {
    const x = column(i);
    const r = radius + i * pitch;
    const from = endOf(`[data-from="${session}"]`);
    const to = endOf(`[data-to="${session}"]`);
    const gap = holeAt(hole, x);
    const stop = round(hole.y - gap);
    const start = `M${from.x} ${from.y}${turnDown(x, from.y, r)}`;
    if (RESTARTED.includes(session)) {
      const stopped = endOf(`[data-stopped="${session}"]`);
      const restarted = endOf(`[data-restarted="${session}"]`);
      add(`${start}V${stopped.y}`, "old");
      add(`M${restarted.x} ${restarted.y}${turnDown(x, restarted.y, radius)}V${stop}`);
    } else {
      add(`${start}V${stop}`, session === CURRENT ? "" : "old");
    }
    add(`M${x} ${round(hole.y + gap)}${turnBack(x, to.y, r + pitch, to.x)}`);
  });

  // The search: a question spreads from one point, and one line answers.
  const waves = boxOf(one(".waves"));
  const x = wide ? 80 : 20;
  const y = snap(waves.top + waves.height / 2, 3);
  const answer = snap(last - ORDER.length * pitch, 3);
  const found = endOf('[data-to="found"]');
  add(
    ripples(
      {
        x,
        y,
        half: waves.height / 2,
        reach: answer - radius - x - (wide ? 30 : 10),
        gap: wide ? 10 : 7,
      },
      round,
    ),
  );
  add(
    `M${x} ${y}${turnDown(answer, y, radius)}${turnBack(answer, snap(found.y, 3), radius, found.x)}`,
    "heavy",
  );

  one("svg.run").replaceChildren(...paths);
  document.documentElement.classList.add("drawn");
}

/** A block of output needs the keyboard's focus only while it scrolls. */
function focusScrollers() {
  for (const block of document.querySelectorAll<HTMLElement>("pre[role=region]")) {
    if (block.scrollWidth > block.clientWidth) block.tabIndex = 0;
    else block.removeAttribute("tabindex");
  }
}

function update() {
  focusScrollers();
  draw();
}

export function start() {
  // On a narrow screen the list scrolls. Start at VERSION, where "(old)" shows.
  const list = one("pre.list");
  list.scrollLeft = Number(list.dataset.start);
  update();
  void document.fonts.ready.then(update);
  window.addEventListener("resize", update);
}
