import { existsSync, readFileSync, statSync } from "node:fs";
import { dirname, join, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";
import type { MdastPluginEntry } from "satteri";
import { BASE, REPO, anchorsOf, docPages, headingSlug, pageUrl, repoRoot } from "../pages.ts";

const published = new Map(
  Object.entries(docPages).map(([path, page]) => [join(repoRoot, path), page]),
);

/**
 * Maps a link in a published doc to its address on the site. A link to another
 * published doc goes to its page, and a link to any other repository file goes
 * to GitHub. The fragment carries over, since the site and GitHub give headings
 * the same anchors. A link to a file or a heading that isn't there fails the
 * build. verify-build.ts checks the fragments of links within the site.
 */
export function siteLink(url: string, fromFile: string): string {
  // The README links the docs by their full GitHub address, so they work on
  // package sites too.
  const absolute = url.match(new RegExp(`^${REPO}/(?:blob|tree)/main/([^#?]+)(#.*)?$`));
  if (!absolute && /^[a-z][a-z0-9+.-]*:|^\/|^#/i.test(url)) return url;

  const [path = "", fragment] = absolute ? [absolute[1], absolute[2]?.slice(1)] : url.split("#", 2);
  const target = absolute ? join(repoRoot, path) : resolve(dirname(fromFile), decodeURI(path));
  const fromRepo = relative(repoRoot, target).split(sep).join("/");
  if (fromRepo.startsWith("..") || !existsSync(target)) {
    throw new Error(`${fromFile} links to a file that isn't there: ${url}`);
  }

  const hash = fragment ? `#${fragment}` : "";
  const page = pageUrl(fromRepo);
  if (page) return page + hash;

  const part = docPages[fromRepo];
  if (part?.section && fragment === headingSlug(part.section)) {
    return `${BASE}${part.slug}/`;
  }

  if (fragment && fromRepo.endsWith(".md")) {
    if (!anchorsOf(readFileSync(target, "utf8")).has(fragment)) {
      throw new Error(`${fromFile} links to a heading that isn't there: ${url}`);
    }
  }
  const kind = statSync(target).isDirectory() ? "tree" : "blob";
  return `${REPO}/${kind}/main/${fromRepo}${hash}`;
}

/**
 * Prepares the published docs for the site. Starlight shows the page title, so
 * this drops each file's top heading, and it rewrites links with siteLink. A
 * code block without a language, which would show uncolored, fails the build.
 * Other Markdown passes through untouched.
 */
export const docsForSite: MdastPluginEntry = ({ fileURL }) => {
  if (!fileURL) return null;
  const file = fileURLToPath(fileURL);
  if (!published.has(file)) return null;

  let titleDropped = false;
  return {
    name: "claudes-docs-for-site",
    heading(node, ctx) {
      if (node.depth !== 1 || titleDropped) return;
      titleDropped = true;
      ctx.removeNode(node);
    },
    code(node) {
      if (node.lang) return;
      const start = node.value.split("\n", 1)[0];
      throw new Error(`${file} has a code block without a language, starting "${start}"`);
    },
    link(node, ctx) {
      ctx.setField(node, "url", siteLink(node.url, file));
    },
    definition(node, ctx) {
      ctx.setField(node, "url", siteLink(node.url, file));
    },
  };
};
