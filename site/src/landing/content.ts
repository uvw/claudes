import { fromReadme } from "./readme.ts";

/** More commands: the line object, which is also the anchor, the command, and a text of HTML. */
export const more = [
  {
    object: "mv",
    command: "claudes session mv",
    text: "The work outgrew its directory. Copy the session to the new one, and resume it there.",
  },
  { object: "hop", command: "claudes hop", text: "Move running sessions to another account." },
  {
    object: "ping",
    command: "claudes ping",
    text: "Send a session a message without opening it. If it’s running, that interrupts it.",
  },
  {
    object: "logs",
    command: "claudes logs -f",
    text: "Follow a session’s prompts, replies, and tools as they happen.",
  },
  {
    object: "team",
    command: "claudes team ls",
    text: "See an agent team’s teammates and tasks, beyond the lead.",
  },
  {
    object: "mcp",
    command: "claudes mcp ls",
    text: "See which MCP servers a session has, and which are on.",
  },
  {
    object: "triage",
    command: "claudes session triage",
    text: "Sort old sessions into remove, review, and keep.",
  },
  {
    object: "gc",
    command: "claudes session gc",
    text: "Move the junk to the trash. <code>session restore</code> puts it back; on Windows, the Recycle Bin does.",
  },
  {
    object: "skill",
    command: "claudes skill",
    text: "Teach your agent all of this, then just ask: “restart my agents after the update”.",
  },
];

/** What a session keeps on its way to another computer: a lead, and a text of HTML. */
export const travels = [
  {
    lead: "It fits the new computer.",
    text: "Run the import inside your clone of the repository. Claudes maps the paths Claude Code reads to it, even from <code>C:\\</code> to <code>/home</code>.",
  },
  {
    lead: "It remembers.",
    text: "The conversation, the subagents’ work, and the file history come along, so <code>/rewind</code> still works. Commit and push your changes first: those travel with git.",
  },
  {
    lead: "It gets its bearings.",
    text: "With <code>--handoff</code>, your own Claude writes a note before the session leaves: the goal, where things stand, and what’s next.",
  },
  {
    lead: "It stays yours.",
    text: "Claudes writes a file, tells you where it is and what’s in it, and stops there. It never sends your sessions anywhere. The file holds everything the session saw, secrets included. Encrypt it, copy it, or hand it to a script: the next step is yours.",
  },
];

/** The ways to install Claudes, each with its commands, which must be the README's. */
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
