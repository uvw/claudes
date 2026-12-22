import { readRepoFile, REPO } from "../pages.ts";
import { fromReadme } from "./readme.ts";

/** The day someone last held the table against Claude Code, and the version it was then. */
export const checked = { date: "2026-12-22", version: "2.1.355" };

/**
 * What Claude Code leaves open today: the job, how Claude Code does it, and how Claudes does.
 * `href` is the part of the landing page that says more. The last two may hold HTML.
 */
export const gaps = [
  {
    href: "#take-a-session-with-you",
    want: "Take a local session to another computer",
    claude: "Brings cloud sessions down",
    claudes: "<code>session export</code>, <code>session import</code>",
  },
  {
    href: "#find-an-old-session",
    want: "Find a session by what was said in it",
    claude: "Can read the transcripts, for tokens",
    claudes: "<code>session search</code>, for none",
  },
  {
    href: "#keep-them-running",
    want: "Restart sessions after an update",
    claude: "Restarts one, or all of them",
    claudes: "Restarts the outdated ones, and skips your pins",
  },
  {
    href: "#ping",
    want: "Message a running session from the shell",
    claude: "Has no command for it",
    claudes: "<code>ping</code>",
  },
  {
    href: "#gc",
    want: "Clean up old sessions",
    claude: "Deletes a project’s data",
    claudes: "<code>session gc</code>, by way of the trash",
  },
];

export const checkedOn = new Date(checked.date).toLocaleDateString("en-US", {
  dateStyle: "long",
  timeZone: "UTC",
});

// Raising the newest Claude Code version Claudes is tested with fails the build here, until
// someone checks the table against that version too.
const COMPAT = "internal/compat/compat.go";
const tested = readRepoFile(COMPAT).match(/^var Tested = Range\{.*\bMax: "(\d+\.\d+\.\d+)"/m)?.[1];
if (!tested) throw new Error(`${COMPAT} no longer has the Max of Tested where gaps.ts reads it`);
if (checked.version.localeCompare(tested, "en", { numeric: true }) < 0) {
  throw new Error(
    `"Today's gaps" was checked against Claude Code ${checked.version}, and ${COMPAT} is at ${tested}. ` +
      `Check each row of site/src/landing/gaps.ts against ${tested} or later, then raise its date and version.`,
  );
}

// The README has the same table, with straight quotes and its own links.
const asMarkdown = (html: string) => html.replace(/<\/?code>/g, "`").replaceAll("’", "'");
fromReadme(`As of ${checkedOn}, and Claude Code ${checked.version}.`);
const readmeRows = readRepoFile("README.md")
  .replace(/ {2,}/g, " ")
  .replace(/\]\([^)]*\)/g, "]");
for (const { want, claude, claudes } of gaps) {
  const row = `| [${want}] | ${asMarkdown(claude)} | ${asMarkdown(claudes)} |`;
  if (!readmeRows.includes(row)) {
    throw new Error(`"Today's gaps" in README.md and site/src/landing/gaps.ts differ on "${want}"`);
  }
}

export const ISSUES = `${REPO}/issues`;
