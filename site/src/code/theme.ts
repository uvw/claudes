import type { ThemeObjectOrShikiThemeName } from "@astrojs/starlight/expressive-code";

/** The colors of one mode. Paper, ink, and dim are the ones in styles/tokens.css. */
interface Colors {
  paper: string;
  ink: string;
  dim: string;
  blue: string;
  plum: string;
  green: string;
  brick: string;
}

/**
 * A quiet theme of four muted hues: blue for what runs and for keys, plum for
 * flags, green for text, and brick for variables, numbers, and constants. None
 * is the ochre that marks an old version. A typed command in a terminal session
 * is bold, so it stands out from what it printed.
 */
function theme(type: "light" | "dark", colors: Colors) {
  const { paper, ink, dim, blue, plum, green, brick } = colors;
  return {
    name: `claudes-${type}`,
    type,
    colors: { "editor.background": paper, "editor.foreground": ink },
    tokenColors: [
      { scope: "meta.typed", settings: { foreground: ink, fontStyle: "bold" } },
      {
        scope: [
          "entity.name.command",
          "entity.name.function",
          "entity.name.tag.yaml",
          "support.function",
          "support.type.property-name",
          "storage.type",
          "source.fish keyword",
        ],
        settings: { foreground: blue },
      },
      { scope: "constant.other.option", settings: { foreground: plum } },
      { scope: "string", settings: { foreground: green } },
      // A shell's grammar calls every argument a string.
      {
        scope: ["string.unquoted.argument.shell", "string.unquoted.argument.fish"],
        settings: { foreground: ink },
      },
      {
        scope: [
          "string.unquoted.argument.shell constant.other.option",
          "string.unquoted.argument constant.other.option",
        ],
        settings: { foreground: plum },
      },
      {
        scope: ["constant.numeric", "constant.language", "variable", "support.variable"],
        settings: { foreground: brick },
      },
      { scope: ["keyword", "punctuation.prompt"], settings: { foreground: dim, fontStyle: "" } },
      {
        scope: ["comment", "punctuation.definition.comment"],
        settings: { foreground: dim, fontStyle: "" },
      },
    ],
  } satisfies ThemeObjectOrShikiThemeName;
}

export const codeThemes = [
  theme("dark", {
    paper: "#0f1112",
    ink: "#d8dcdb",
    dim: "#8d9496",
    blue: "#8fb4d1",
    plum: "#c3a3d0",
    green: "#9cc3a0",
    brick: "#dc9f8d",
  }),
  theme("light", {
    paper: "#eceeed",
    ink: "#15181a",
    dim: "#575e61",
    blue: "#2a5375",
    plum: "#6b4379",
    green: "#2f5f3d",
    brick: "#8a4232",
  }),
];
