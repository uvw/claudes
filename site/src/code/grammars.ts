import type { LanguageRegistration } from "shiki";

/**
 * A terminal session: `$ ` and what was typed, then what it printed. The
 * bundled grammar marks no flags in what was typed. Everything printed stays
 * one plain token.
 */
const consoleSession: LanguageRegistration = {
  name: "console",
  scopeName: "text.console",
  repository: {},
  patterns: [
    {
      name: "meta.typed.console",
      begin: "^(\\$) ",
      beginCaptures: { 1: { name: "punctuation.prompt.console" } },
      end: "$",
      patterns: [
        { name: "comment.line.console", match: "(?<=\\s)#.*$" },
        { name: "string.quoted.console", match: "\"[^\"]*\"|'[^']*'" },
        {
          name: "entity.name.command.console",
          match: "(?<=^\\$ |[|;&] )[\\w./~-]+",
        },
        {
          name: "constant.other.option.console",
          match: "(?<=\\s)--?[A-Za-z][\\w-]*",
        },
        { name: "keyword.operator.console", match: "[|;<>]|&&" },
      ],
    },
    { name: "markup.output.console", match: "^.+$" },
  ],
};

/** Adds what the PowerShell grammar leaves plain: programs, their flags, and URLs. */
const powershellCommands: LanguageRegistration = {
  name: "powershell-commands",
  scopeName: "powershell.commands",
  injectTo: ["source.powershell"],
  injectionSelector: "L:source.powershell -comment -string",
  repository: {},
  patterns: [
    { name: "string.unquoted.url.powershell", match: "https?://[^\\s|)]+" },
    {
      name: "constant.other.option.powershell",
      match: "(?<=\\s)--?[A-Za-z][\\w-]*",
    },
    {
      name: "entity.name.command.powershell",
      match:
        "(?:(?<=[|;({&] )|(?<=[({&])|^\\s*)(?!(?:if|else|foreach|function)\\b)[A-Za-z][\\w-]*(?=[\\s)|]|$)",
    },
  ],
};

export const grammars = [consoleSession, powershellCommands];
