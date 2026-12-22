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
 * Says where code in a sentence or a table may wrap. A browser may break a line
 * after any dash, so a flag such as `--dry-run` is kept whole. A long path may
 * break after its slashes and underscores. Code blocks have tags inside their code, so only
 * code outside them matches.
 */
function wrapCode(html: string): string {
  return html.replace(
    /(<code[^>]*>)([^<]+)(<\/code>)/g,
    (_, open: string, text: string, close: string) =>
      open +
      text.replace(/\S+/g, (word) => {
        if (/^\[?-/.test(word)) return `<span class="whole">${word}</span>`;
        if (word.length > 14) return word.replace(/[/\\_]+/g, "$&<wbr>");
        return word;
      }) +
      close,
  );
}

/**
 * Sets what each block's Copy button copies. A terminal session gives only the
 * commands, without the prompt or what they printed. Plain output gets no
 * button.
 */
function copyWhatIsTyped(html: string): string {
  return html.replace(/<figure[^>]*>[\s\S]*?<\/figure>/g, (figure: string) => {
    const language = figure.match(/<pre[^>]* data-language="([^"]*)"/)?.[1];
    if (language === "text") {
      return figure.replace(/<div class="copy">[\s\S]*?<\/div>/, "");
    }
    if (language !== "console") return figure;
    return figure.replace(
      /( data-code=")([^"]*)(")/,
      (_, start: string, code: string, end: string) => {
        // Lines are separated by U+007F here.
        const typed = code
          .split("\u007f")
          .filter((line) => line.startsWith("$ "))
          .map((line) => line.slice(2));
        if (typed.length === 0) {
          throw new Error(`A console block has no command: ${code}`);
        }
        return start + typed.join("\u007f") + end;
      },
    );
  });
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
          rendered.html = withObjects(copyWhatIsTyped(wrapCode(rendered.html)), path, page);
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
