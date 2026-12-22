import { existsSync, readFileSync } from "node:fs";
import { join, resolve } from "node:path";
import process from "node:process";

export const SITE = "https://uvw.github.io";
export const BASE = "/claudes/";
export const REPO = "https://github.com/uvw/claudes";

export const TITLE = "Claudes: a pocketknife for your Claude Code sessions";
export const DESCRIPTION =
  "Take Claude Code sessions to another computer, find old ones, and keep them running, all from the command line.";

/** The picture a link to the site shows. */
export const CARD = `${SITE}${BASE}assets/social-preview.png`;
export const CARD_ALT =
  "The name Claudes in thin lines, with the words: A pocketknife for your Claude Code sessions. Beside them, a sheet of lines steps up from an old version to a new one, and one line stays behind.";

// From the working directory, which Astro's scripts set to site/. The built pages run from
// site/dist/, so import.meta.url would point there.
export const repoRoot = resolve(process.cwd(), "..");
if (!existsSync(join(repoRoot, "site", "astro.config.mjs"))) {
  throw new Error(`Run the site's scripts from site/, not ${process.cwd()}`);
}

/** Reads a repository file, given its path from the repository root. */
export function readRepoFile(path: string): string {
  return readFileSync(join(repoRoot, path), "utf8").replaceAll("\r\n", "\n");
}

export interface DocPage {
  /** The page's path under the base, without slashes. */
  slug: string;
  title: string;
  /** The page's name in the sidebar and in the links to the next page: one word. */
  label: string;
  description: string;
  /** Publishes only this `##` section of the file. */
  section?: string;
  /** The line object drawn beside each of these headings, by anchor. */
  objects?: Record<string, string>;
}

/**
 * The docs the site publishes, by path from the repository root, in the
 * sidebar's order. The files stay the only source: a link from one into the
 * rest of the repository goes to GitHub.
 */
export const docPages: Record<string, DocPage> = {
  "docs/install.md": {
    slug: "install",
    title: "Installing Claudes",
    label: "Installation",
    description:
      "Every way to install Claudes on macOS, Linux, and Windows, set up your shell, add the agent skill, upgrade, and uninstall.",
  },
  "README.md": {
    slug: "commands",
    title: "Commands",
    label: "Commands",
    description: "Every Claudes command and what it does.",
    section: "Commands",
  },
  "docs/guide.md": {
    slug: "guide",
    title: "Using Claudes",
    label: "Guide",
    description:
      "How Claudes names and handles Claude Code sessions, what each kind of command does, and how it keeps work from being lost.",
    objects: {
      safety: "pin",
      "searching-past-sessions": "search",
      "moving-sessions-between-machines": "pause",
      "moving-a-session-to-another-directory": "mv",
      "cleaning-up-past-sessions": "gc",
      "sorting-past-sessions": "triage",
      "following-a-session": "logs",
      "moving-sessions": "hop",
    },
  },
  "docs/reference.md": {
    slug: "reference",
    title: "Reference",
    label: "Reference",
    description:
      "Claudes’ output formats, exit codes, configuration, compatibility checks, logging, session archives, and files.",
  },
  "docs/security.md": {
    slug: "security",
    title: "Security",
    label: "Security",
    description: "How to report a problem in Claudes, and how to check a download.",
  },
  "docs/changelog.md": {
    slug: "changelog",
    title: "Changelog",
    label: "Changelog",
    description: "What each Claudes release changed.",
  },
};

/** The site path of a doc, or undefined for a file the site doesn't publish whole. */
export function pageUrl(path: string): string | undefined {
  const page = docPages[path];
  return page && !page.section ? `${BASE}${page.slug}/` : undefined;
}

/** Splits Markdown before each line `## `, leaving code blocks alone. */
export function splitSections(source: string): string[] {
  const parts: string[] = [""];
  let fenced = false;
  for (const line of source.split("\n")) {
    if (/^\s*(```|~~~)/.test(line)) fenced = !fenced;
    if (!fenced && line.startsWith("## ")) parts.push("");
    parts[parts.length - 1] += `${line}\n`;
  }
  return parts;
}

/** The anchors GitHub gives a Markdown file's headings. */
export function anchorsOf(source: string): Set<string> {
  const anchors = new Set<string>();
  let fenced = false;
  for (const line of source.split("\n")) {
    if (/^\s*(```|~~~)/.test(line)) fenced = !fenced;
    const heading = fenced ? undefined : line.match(/^#{1,6} (.+)$/)?.[1];
    if (heading === undefined) continue;
    const slug = headingSlug(heading);
    let anchor = slug;
    for (let n = 1; anchors.has(anchor); n++) anchor = `${slug}-${n}`;
    anchors.add(anchor);
  }
  return anchors;
}

/** The anchor GitHub and the site give a heading, before a number for a repeat. */
export function headingSlug(heading: string): string {
  return heading
    .replace(/\[([^\]]*)\]\([^)]*\)/g, "$1")
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s_-]/gu, "")
    .trim()
    .replace(/\s/g, "-");
}
