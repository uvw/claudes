import { fromReadme } from "./readme.ts";

/** What else claudes does: the line object, the command, and a sentence, which may hold HTML. */
export const more = [
  {
    object: "pin",
    command: "claudes pin",
    text: "Pin a session, and <code>restart</code>, <code>pause</code>, and <code>gc</code> leave it alone unless you add <code>--pinned</code> or name it.",
  },
  {
    object: "ping",
    command: "claudes ping",
    text: 'Send sessions a message, such as <code>-m "go on"</code>.',
  },
  { object: "hop", command: "claudes hop", text: "Move running sessions to another account." },
  {
    object: "logs",
    command: "claudes logs -f",
    text: "Follow a session’s prompts, replies, and tools as they happen.",
  },
  {
    object: "mv",
    command: "claudes session mv",
    text: "Copy a session to another directory, so it resumes there. The original stays.",
  },
  {
    object: "gc",
    command: "claudes session gc",
    text: "Move empty sessions, old copies, and leftovers to the system trash. <code>session restore</code> puts one back.",
  },
];

/** The ways to install claudes, each with its commands, which must be the README's. */
export const ways = [
  { name: "Homebrew, on macOS or Linux", commands: ["brew install uvw/tap/claudes"] },
  {
    name: "Scoop, on Windows",
    commands: [
      "scoop bucket add uvw https://github.com/uvw/scoop-bucket",
      "scoop install uvw/claudes",
    ],
  },
  {
    name: "Script, on macOS or Linux",
    commands: [
      "curl -fsSL https://github.com/uvw/claudes/releases/latest/download/install.sh | sh",
    ],
  },
  {
    name: "Script, in PowerShell",
    commands: ["irm https://github.com/uvw/claudes/releases/latest/download/install.ps1 | iex"],
  },
  { name: "Go", commands: ["go install github.com/uvw/claudes/cmd/claudes@latest"] },
].map((way) => ({ ...way, commands: way.commands.map(fromReadme) }));
