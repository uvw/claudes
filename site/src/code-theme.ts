import type { ThemeObjectOrShikiThemeName } from "@astrojs/starlight/expressive-code";

/** Code in ink, with comments dimmed: tokens.css has the same colors. */
function theme(type: "light" | "dark", paper: string, ink: string, dim: string) {
  return {
    name: `claudes-${type}`,
    type,
    colors: { "editor.background": paper, "editor.foreground": ink },
    tokenColors: [
      {
        scope: ["comment", "punctuation.definition.comment"],
        settings: { foreground: dim },
      },
    ],
  } satisfies ThemeObjectOrShikiThemeName;
}

export const codeThemes = [
  theme("dark", "#0f1112", "#d8dcdb", "#8d9496"),
  theme("light", "#eceeed", "#15181a", "#575e61"),
];
