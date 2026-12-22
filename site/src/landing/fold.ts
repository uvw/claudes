import { WORD_STEPS, letters } from "../figures/wordmark.ts";
import { Pixels, round } from "./pixels.ts";

// Folds the page's top into one slim bar as the page scrolls. Every piece first moves as the page
// does, and stops when it reaches its place in the bar, so the scroll position alone sets the
// picture. The wordmark's strokes get shorter, never thinner. The line that runs out of its "s"
// becomes the bar's lower edge, and breaks where words have to cross it, as a session's line does
// at a restart.

/** The scroll distance the fold takes: the top is 350 pixels high, and the bar 50. */
const DISTANCE = 300;
/** The bar's lower edge, and the top of its 25-pixel line of text. */
const BAR = 50;
const TEXT = 13;
const LINE = 25;

interface Layout {
  width: number;
  /** The left margin. */
  margin: number;
  /** The wordmark's step across and down, open and folded, and its top. */
  step: { x: Range; y: Range; top: Range };
  /** The links: their top when open, and their size, gap, and left edge. */
  nav: { top: number; size: Range; gap: Range; left: Range; width: Range };
  /** Whether the tagline fits in the bar between the name and the links. */
  tagline: boolean;
}

/** A length with the top open, and folded. */
type Range = [number, number];

/** How far `value` is from `from` to `to`, from 0 to 1. */
const part = (value: number, from: number, to: number) =>
  Math.min(Math.max((value - from) / (to - from), 0), 1);
const mix = ([from, to]: Range, t: number) => from + (to - from) * t;

interface Box {
  left: number;
  right: number;
  top: number;
  bottom: number;
}

/** The left edge of the tagline in the bar, past the name and the line that drops from it. */
const TAGLINE = 80 + (WORD_STEPS + 1) * 6 + 26;

function layoutOf(nav: HTMLElement, tagline: number): Layout {
  const width = document.documentElement.clientWidth;
  const names = [...nav.children].map((link) =>
    (link.querySelector("b") ?? link).textContent.trim(),
  );
  const span = (size: number, gap: number) =>
    (names.join("").length * size) / 2 + (names.length - 1) * gap;
  if (window.innerWidth <= 900) {
    const [open, folded] = [span(20, 30), span(16, 14)];
    return {
      width,
      margin: 20,
      step: { x: [10, 5], y: [25, 10], top: [25, 8] },
      nav: {
        top: 125,
        size: [20, 16],
        gap: [30, 14],
        left: [20, width - 20 - folded],
        width: [open, folded],
      },
      tagline: false,
    };
  }
  const links = span(20, 30);
  const left = width - 80 - links;
  return {
    width,
    margin: 80,
    step: { x: [20, 6], y: [50, 11], top: [25, 5] },
    nav: { top: 100, size: [20, 20], gap: [30, 30], left: [left, left], width: [links, links] },
    tagline: TAGLINE + tagline * 10 + 30 <= left,
  };
}

export function start() {
  const root = document.documentElement;
  const header = document.querySelector<HTMLElement>("header");
  const mark = header?.querySelector<HTMLElement>(".mark");
  const nav = header?.querySelector<HTMLElement>("nav");
  const paper = header?.querySelector<HTMLElement>(".paper");
  const strokes = header?.querySelector<SVGPathElement>(".fold path");
  const rows = [...document.querySelectorAll<HTMLElement>("h1 > span")];
  if (!header || !mark || !nav || !paper || !strokes || rows.length !== 2) return;

  const still = window.matchMedia("(prefers-reduced-motion: reduce)");
  const tagline = rows.map((row) => row.textContent).join(" ").length;
  let layout = layoutOf(nav, tagline);
  let pixels = new Pixels();
  let drawn = -1;

  /** Puts a row of the headline at a place and a size, with strokes one pixel wide. */
  const place = (row: HTMLElement, x: number, y: number, size: number): Box => {
    row.style.transform = `translate(${round(x)}px, ${round(y)}px)`;
    row.style.fontSize = `${size}px`;
    // The thin weight's strokes are 0.018em wide, so smaller type needs an outline to keep them at
    // one pixel. At the end the light weight, drawn for this size, takes over.
    const done = size === 20;
    row.style.fontWeight = done ? "300" : "";
    row.style.webkitTextStrokeWidth = done ? "" : `${round(Math.max(1.08 - size * 0.018, 0))}px`;
    const length = (row.textContent.length * size) / 2;
    return { left: x, right: x + length, top: y + size * 0.26, bottom: y + size * 1.2 };
  };

  const draw = () => {
    const scrolled = Math.max(window.scrollY, 0);
    // With reduced motion the top scrolls away, and the bar is there once it's gone.
    const s = still.matches ? (scrolled < DISTANCE ? 0 : DISTANCE) : Math.min(scrolled, DISTANCE);
    root.classList.toggle("folding", !still.matches || s > 0);
    if (s === drawn) return;
    drawn = s;

    const { margin, step, width, nav: links } = layout;
    const snap = (value: number) => pixels.snap(value);
    const open = { base: step.top[0] + 3 * step.y[0], line: step.top[0] + step.y[0] };
    const base = step.top[1] + 3 * step.y[1];

    // The wordmark: its baseline moves with the page, and its top stays near the window's.
    const folded = part(s, 0, open.base - base);
    const x = mix(step.x, folded);
    const y = mix(step.y, folded);
    const top = mix(step.top, folded);
    const word = letters((px, py) => [snap(margin + px * x + 0.5), snap(top + (py + 1) * y + 0.5)]);
    const end = margin + WORD_STEPS * x;

    // The links stop at the bar's line of text. On a phone they also slide up beside the name.
    const navTop = Math.max(links.top - s, TEXT);
    const aside = part(s, 0, links.top - base - 5);
    const navLeft = mix(links.left, aside);
    const navSize = Math.round(mix(links.size, aside));
    nav.style.transform = `translate(${round(navLeft)}px, ${round(navTop)}px)`;
    nav.style.fontSize = `${navSize}px`;
    nav.style.gap = `${round(mix(links.gap, aside))}px`;
    const boxes: Box[] = [
      {
        left: navLeft,
        right: navLeft + mix(links.width, aside),
        top: navTop,
        bottom: navTop + LINE,
      },
    ];

    // The headline: the first row slides beside the name, then the second goes along the line, and
    // up into the bar in two steps.
    if (layout.tagline && s > 0) {
      const size = Math.round(mix([60, 20], part(s, 20, 185)));
      const left = mix([margin, TAGLINE], part(s, 70, 150));
      const first = Math.max(200 - s, TEXT);
      const [one, two] = rows as [HTMLElement, HTMLElement];
      boxes.push(place(one, left, first, size));
      const along = part(s, 187, 255);
      const up = Math.ceil((1 - part(s, 255, 295)) * 2) / 2;
      const beside = (one.textContent.length + 1) * 10;
      boxes.push(place(two, left + beside * along, first + size * 1.25 * up, size));
    }
    const moved = layout.tagline && s > 0;
    root.classList.toggle("moved", moved);
    if (!moved) for (const row of rows) row.removeAttribute("style");

    // The line, from the "s" down to the bar's edge and across the page.
    const edge = snap(mix([open.line, BAR], folded) + 0.5);
    const riser = snap(end + mix([step.x[0], step.x[1] * 2.2], folded) + 0.5);
    const from = round(mix([riser, 0], part(s, 185, DISTANCE)));
    let line = `M${snap(end + 0.5)} ${snap(top + y + 0.5)}H${riser}V${edge}`;
    let at = from;
    for (const box of boxes.sort((a, b) => a.left - b.left)) {
      if (box.top - 3 > edge || box.bottom + 3 < edge || box.right + 10 < at) continue;
      if (box.left - 10 > at) line += `M${at} ${edge}H${round(box.left - 10)}`;
      at = round(box.right + 10);
    }
    if (at < width) line += `M${at} ${edge}H${width}`;
    strokes.setAttribute("d", word + line);

    paper.style.height = `${edge}px`;
    mark.style.width = `${round(end - margin)}px`;
    mark.style.height = `${round(3 * y)}px`;
    mark.style.transform = `translate(${margin}px, ${round(top)}px)`;
    header.style.setProperty("--scrolled", `${-s}px`);
  };

  let waiting = false;
  const request = () => {
    if (waiting) return;
    waiting = true;
    requestAnimationFrame(() => {
      waiting = false;
      draw();
    });
  };
  const measure = () => {
    layout = layoutOf(nav, tagline);
    pixels = new Pixels();
    drawn = -1;
    draw();
  };
  window.addEventListener("scroll", request, { passive: true });
  window.addEventListener("resize", measure);
  window.addEventListener("pageshow", measure);
  still.addEventListener("change", measure);
  root.classList.add("folds");
  measure();
}
