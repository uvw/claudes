import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { defineCollection } from "astro:content";
import type { Loader } from "astro/loaders";
import { docsSchema } from "@astrojs/starlight/schema";
import { lineObject } from "./figures/objects.ts";
import { type DocPage, docPages, readRepoFile, repoRoot, splitSections } from "./pages.ts";

/** The Markdown a doc becomes on the site: all of it, or the one section its page shows. */
function pageSource(path: string, page: DocPage): string {
  const source = readRepoFile(path);
  if (!page.section) return source;
  const heading = `## ${page.section}\n`;
  const section = splitSections(source).find((part) => part.startsWith(heading));
  if (!section) throw new Error(`${path} has no "${heading.trim()}" section`);
  return section.slice(heading.length);
}

/**
 * Keeps a flag such as `--dry-run` on one line. A browser may break a line after
 * any of its dashes. Code blocks have tags inside their code, so only code in a
 * sentence or a table matches.
 */
function wholeFlags(html: string): string {
  return html.replace(
    /(<code[^>]*>)([^<]+)(<\/code>)/g,
    (_, open: string, text: string, close: string) =>
      open +
      text.replace(/\S*-\S*/g, (word) =>
        word.length > 24 ? word : `<span class="whole">${word}</span>`,
      ) +
      close,
  );
}

/** Puts each heading's line object in front of it. */
function withObjects(html: string, path: string, page: DocPage): string {
  for (const [anchor, name] of Object.entries(page.objects ?? {})) {
    const heading = new RegExp(`<h[23][^>]* id="${anchor}"`);
    const at = html.search(heading);
    if (at === -1) throw new Error(`${path} has no heading with the anchor ${anchor}`);
    // Starlight wraps each heading in a <div> that holds its link.
    const wrapper = html.lastIndexOf('<div class="sl-heading-wrapper', at);
    const start = wrapper !== -1 && !html.slice(wrapper, at).includes("</div>") ? wrapper : at;
    html = html.slice(0, start) + lineObject(name, 120, 14, "doc-object") + html.slice(start);
  }
  return html;
}

/**
 * Loads the published docs, which have no frontmatter, and gives each its title
 * and description. Rendering each with its own file URL lets docs-for-site.ts
 * rewrite its links.
 */
function repoDocs(): Loader {
  return {
    name: "claudes-repo-docs",
    async load({ store, parseData, renderMarkdown, generateDigest, watcher, logger }) {
      const sync = async () => {
        const entries = [];
        for (const [path, page] of Object.entries(docPages)) {
          const body = pageSource(path, page);
          const { slug: id, title, description } = page;
          const data = await parseData({ id, data: { title, description } });
          const fileURL = pathToFileURL(join(repoRoot, path));
          const rendered = await renderMarkdown(body, { fileURL });
          rendered.html = withObjects(wholeFlags(rendered.html), path, page);
          entries.push({ id, data, body, rendered, digest: generateDigest(rendered.html) });
        }
        store.clear();
        for (const entry of entries) store.set(entry);
      };
      await sync();
      const files = Object.keys(docPages).map((path) => join(repoRoot, path));
      for (const file of files) watcher?.add(file);
      // In dev, a file an editor is still saving can read as half written. The
      // pages keep the last good version until the next save.
      watcher?.on("change", (changed) => {
        if (!files.includes(changed)) return;
        void sync().catch((error) => logger.warn(`Kept the last good version: ${error}`));
      });
    },
  };
}

export const collections = {
  docs: defineCollection({ loader: repoDocs(), schema: docsSchema() }),
};
