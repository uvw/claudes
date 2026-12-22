import { output } from "./readme.ts";

/** The four sessions in the README's example, whose lines run down the page. */
export const SESSIONS = ["release-notes", "flaky-tests", "api-refactor", "docs"];
/** The two of them that the example restarts. */
const RESTARTED = ["api-refactor", "docs"];

const escape = (text: string) =>
  text.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");
const dim = (text: string) => `<span class="dim">${text}</span>`;
const prompt = (line: string) => `${dim("$")} <b>${escape(line.slice(2))}</b>`;

/** The place in the page a session's line starts, stops, or starts again. */
const mark = (kind: string, session: string, html: string) =>
  `<span data-${kind}="${session}">${html}</span>`;

const list = output("claudes ls");
const [listCommand = "", listHead = "", ...listRest] = list;
const listRows = listRest.slice(0, SESSIONS.length);
if (!listRows.every((row, i) => row.endsWith(`  ${SESSIONS[i]}`))) {
  throw new Error(`"claudes ls" in README.md no longer lists ${SESSIONS.join(", ")}`);
}

/** The column narrow screens start at, where "(old)" shows. */
export const versionColumn = listHead.indexOf("VERSION");

const old = (html: string) => html.replace(/\d+\.\d+\.\d+ \(old\)/, '<span class="old">$&</span>');

/** `claudes ls`, as the README shows it. */
export const listHtml = [
  `<span class="pin">${prompt(listCommand)}</span>`,
  dim(listHead),
  listRows
    .map(
      (row, i) => `<span class="row">${mark("from", SESSIONS[i] ?? "", old(escape(row)))}</span>`,
    )
    .join(""),
  `<span class="pin note">${escape(listRest.slice(SESSIONS.length).join("\n").trim())}</span>`,
].join("\n");

/** `claudes restart --outdated --ping`, as the README shows it. */
export const restartHtml = output("claudes restart --outdated --ping")
  .map((line, i) => {
    if (i === 0) return prompt(line);
    if (/^ +ID /.test(line)) return dim(line);
    const session = RESTARTED.find((name) => line.includes(`  ${name}`));
    if (!session) return escape(line);
    return mark(line.startsWith("  restarted") ? "restarted" : "stopped", session, escape(line));
  })
  .join("\n");
for (const session of RESTARTED) {
  for (const kind of ["stopped", "restarted"]) {
    if (!restartHtml.includes(`data-${kind}="${session}"`)) {
      throw new Error(`"claudes restart" in README.md no longer shows ${session} ${kind}`);
    }
  }
}

/** The session that crosses to the other computer. */
const TRAVELS = "api-refactor";

/** A command's output, with the place its session's line leaves from or arrives at. */
function crossing(command: string, verb: string, kind: string): string {
  const lines = output(command);
  const at = lines.findIndex((line) => line.startsWith(`${verb} ${TRAVELS} `));
  if (at === -1) throw new Error(`"${command}" in README.md no longer says "${verb} ${TRAVELS}"`);
  return lines
    .map((line, i) => {
      if (i === 0) return prompt(line);
      if (i === at) return mark(kind, TRAVELS, escape(line));
      return /^RULE /.test(line) ? dim(line) : escape(line);
    })
    .join("\n");
}

/** `claudes session export` and `claudes session import`, as the README shows them. */
export const exportHtml = crossing(
  "claudes session export api-refactor --handoff",
  "exported",
  "leaves",
);
export const importHtml = crossing(
  "claudes session import ~/Downloads/api-refactor.claudes.zip --resume",
  "imported",
  "arrives",
);

const search = output("claudes session search lock race -l week");
/** Where the MATCH column starts, so a long match wraps under it. */
export const matchColumn = (search[1] ?? "").indexOf("MATCH");

/** `claudes session search`, as the README shows it. */
export const searchHtml = search
  .map((line, i) => {
    if (i === 0) return `${prompt(line)}\n`;
    if (i === 1) return `${dim(line)}\n`;
    if (/^[0-9a-f]{8} /.test(line)) return `<span class="hang">${escape(line)}</span>`;
    return `${escape(line)}\n`;
  })
  .join("")
  .trimEnd();
