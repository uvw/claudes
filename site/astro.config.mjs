import { satteri } from "@astrojs/markdown-satteri";
import starlight from "@astrojs/starlight";
import { defineConfig } from "astro/config";
import { grammars } from "./src/code/grammars.ts";
import { codeThemes } from "./src/code/theme.ts";
import { docsForSite } from "./src/markdown/docs-for-site.ts";
import { BASE, CARD, CARD_ALT, DESCRIPTION, REPO, SITE, docPages } from "./src/pages.ts";
import { verifyBuild } from "./src/verify-build.ts";

export default defineConfig({
  site: SITE,
  base: BASE,
  trailingSlash: "always",
  // Compression drops the line break between text and a link on the next line,
  // which the hand-written pages rely on for the space between them.
  compressHTML: false,
  markdown: {
    // Smart punctuation would turn the two dashes of a flag into one long dash.
    processor: satteri({
      features: { smartPunctuation: false },
      mdastPlugins: [docsForSite],
    }),
  },
  vite: {
    // The published docs live in the repository, outside the project root.
    server: { fs: { allow: [".."] } },
  },
  integrations: [
    starlight({
      title: "Claudes",
      description: DESCRIPTION,
      favicon: "/assets/icon.svg",
      disable404Route: true,
      markdown: { processedDirs: [".."] },
      social: [{ icon: "github", label: "GitHub", href: REPO }],
      customCss: ["./src/styles/starlight.css"],
      components: {
        Head: "./src/components/starlight/Head.astro",
        SiteTitle: "./src/components/starlight/SiteTitle.astro",
        Footer: "./src/components/starlight/Footer.astro",
      },
      sidebar: Object.values(docPages).map(({ slug, label }) => ({ slug, label })),
      expressiveCode: {
        themes: codeThemes,
        // The theme's colors are readable as they are, so keep them from being adjusted.
        minSyntaxHighlightingColorContrast: 0,
        shiki: { langs: grammars },
        defaultProps: { frame: "none", wrap: false },
        styleOverrides: {
          borderRadius: "0",
          borderColor: "var(--line)",
          codeFontFamily: "var(--sl-font-mono)",
          codeFontSize: "var(--sl-text-code)",
          codeLineHeight: "1.5",
          codePaddingInline: "1.25rem",
          frames: { shadowColor: "transparent" },
        },
      },
      head: [
        {
          tag: "link",
          attrs: { rel: "apple-touch-icon", href: `${BASE}assets/apple-touch-icon.png` },
        },
        { tag: "meta", attrs: { property: "og:image", content: CARD } },
        { tag: "meta", attrs: { property: "og:image:width", content: "1280" } },
        { tag: "meta", attrs: { property: "og:image:height", content: "640" } },
        { tag: "meta", attrs: { property: "og:image:alt", content: CARD_ALT } },
      ],
    }),
    {
      name: "claudes-social-preview",
      hooks: {
        "astro:config:setup": ({ command, injectRoute }) => {
          if (command !== "dev") return;
          injectRoute({
            pattern: "/social-preview/",
            entrypoint: "./src/social/SocialPreview.astro",
          });
        },
      },
    },
    verifyBuild(),
  ],
});
