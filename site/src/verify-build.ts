import { readFileSync, readdirSync } from "node:fs";
import { join, relative, sep } from "node:path";
import { fileURLToPath } from "node:url";
import { inflateSync } from "node:zlib";
import type { AstroIntegration } from "astro";
import { BASE } from "./pages.ts";

/** Fails the build when a page has a broken internal link or a character the font lacks. */
export function verifyBuild(): AstroIntegration {
  return {
    name: "claudes-verify-build",
    hooks: {
      "astro:build:done": ({ dir, logger }) => {
        const dist = fileURLToPath(dir);
        const files = readdirSync(dist, { recursive: true, withFileTypes: true })
          .filter((entry) => entry.isFile())
          .map((entry) => relative(dist, join(entry.parentPath, entry.name)).split(sep).join("/"));
        const pages = new Map(
          files
            .filter((file) => file.endsWith(".html"))
            .map((file) => [file, readFileSync(join(dist, file), "utf8")]),
        );
        const problems = [
          ...brokenLinks(pages, new Set(files)),
          ...missingGlyphs(pages, files, dist),
        ];
        if (problems.length > 0) {
          throw new Error(`The built site has problems:\n${problems.join("\n")}`);
        }
        logger.info(`${pages.size} pages: every internal link and every character checks out`);
      },
    },
  };
}

function brokenLinks(pages: Map<string, string>, files: Set<string>): string[] {
  const ids = new Map(
    [...pages].map(([file, html]) => [
      file,
      new Set([...html.matchAll(/\sid="([^"]*)"/g)].map(([, id]) => decode(id ?? ""))),
    ]),
  );
  const problems = new Set<string>();
  for (const [file, html] of pages) {
    const here = new URL(file.replace(/index\.html$/, ""), `https://site${BASE}`);
    for (const [, attribute = ""] of html.matchAll(/\s(?:href|src)="([^"]*)"/g)) {
      const link = decode(attribute);
      const url = new URL(link, here);
      if (url.host !== here.host || !url.protocol.startsWith("http")) continue;
      const path = decodeURIComponent(url.pathname);
      let target = path.slice(BASE.length);
      if (target === "" || target.endsWith("/")) target += "index.html";
      const fragment = decodeURIComponent(url.hash.slice(1));
      // Pagefind writes its files after this runs.
      if (path.startsWith(`${BASE}pagefind/`)) continue;
      if (!path.startsWith(BASE) || !files.has(target)) {
        problems.add(`${file}: ${link} goes to a page that isn't there`);
      } else if (fragment && fragment !== "top" && !ids.get(target)?.has(fragment)) {
        problems.add(`${file}: ${link} goes to a heading that isn't there`);
      }
    }
  }
  return [...problems];
}

// Every system has a font for these, and Iosevka has none. The guide searches in Japanese.
const systemScripts = /[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}]/u;

function missingGlyphs(pages: Map<string, string>, files: string[], dist: string): string[] {
  const fonts = files.filter((file) => file.endsWith(".woff"));
  if (fonts.length === 0) throw new Error("The build has no fonts to check");
  const covered = fonts
    .map((name) => characters(readFileSync(join(dist, name))))
    .reduce((all, one) => all.intersection(one));
  const missing = new Map<string, string>();
  for (const [file, html] of pages) {
    const text = decode(
      html.replace(/<(script|style)\b[\s\S]*?<\/\1>/g, "").replace(/<[^>]*>/g, ""),
    );
    for (const char of new Set(text)) {
      const code = char.codePointAt(0) ?? 0;
      if (code < 0x20 || covered.has(code) || systemScripts.test(char)) continue;
      missing.set(char, file);
    }
  }
  return [...missing].map(([char, file]) => {
    const code = char.codePointAt(0)?.toString(16).toUpperCase().padStart(4, "0");
    return `${file}: the font has no ${char} (U+${code}). site/hack/fonts.py says how to add it.`;
  });
}

const entities: Record<string, string> = {
  amp: "&",
  lt: "<",
  gt: ">",
  quot: '"',
  apos: "'",
  nbsp: "\u00a0",
};

function decode(html: string): string {
  return html.replace(/&(?:#x([0-9a-f]+)|#(\d+)|(\w+));/gi, (entity, hex, decimal, name) => {
    if (hex) return String.fromCodePoint(Number.parseInt(hex, 16));
    if (decimal) return String.fromCodePoint(Number(decimal));
    return entities[name] ?? entity;
  });
}

/** The code points a WOFF font maps to a glyph, from its cmap table. */
function characters(woff: Buffer): Set<number> {
  if (woff.toString("latin1", 0, 4) !== "wOFF") throw new Error("Not a WOFF font");
  let cmap: Buffer | undefined;
  for (let entry = 44, n = woff.readUInt16BE(12); n > 0; n--, entry += 20) {
    if (woff.toString("latin1", entry, entry + 4) !== "cmap") continue;
    const offset = woff.readUInt32BE(entry + 4);
    const size = woff.readUInt32BE(entry + 8);
    const data = woff.subarray(offset, offset + size);
    cmap = size < woff.readUInt32BE(entry + 12) ? inflateSync(data) : data;
  }
  if (!cmap) throw new Error("The font has no cmap table");

  const found = new Set<number>();
  for (let i = 0; i < cmap.readUInt16BE(2); i++) {
    const at = cmap.readUInt32BE(4 + i * 8 + 4);
    // Format 4 covers the Basic Multilingual Plane, which holds every character the font has.
    if (cmap.readUInt16BE(at) !== 4) continue;
    const segments = cmap.readUInt16BE(at + 6) / 2;
    const ends = at + 14;
    const starts = ends + segments * 2 + 2;
    for (let s = 0; s < segments; s++) {
      const last = cmap.readUInt16BE(ends + s * 2);
      for (let code = cmap.readUInt16BE(starts + s * 2); code <= last && code < 0xffff; code++) {
        found.add(code);
      }
    }
  }
  if (found.size === 0) throw new Error("The font has no format 4 cmap");
  return found;
}
