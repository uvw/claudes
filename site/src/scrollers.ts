/**
 * Lets the keyboard scroll the docs' tables and code blocks, while they are
 * wider than the page. Each code block gets a name of its own, which
 * Starlight's code blocks lack.
 */
export function start() {
  const content = document.querySelector(".sl-markdown-content");
  const names = new Map<Element, string>();
  const observer = new ResizeObserver((entries) => {
    for (const { target } of entries) {
      const name = names.get(target);
      // starlight.css gives a block marked wide more room, so measure it unmarked.
      target.removeAttribute("data-wide");
      if (target.scrollWidth > target.clientWidth) {
        target.setAttribute("tabindex", "0");
        if (!name) continue;
        target.setAttribute("data-wide", "");
        target.setAttribute("role", "region");
        target.setAttribute("aria-label", name);
      } else {
        for (const attribute of ["tabindex", "role", "aria-label"]) {
          target.removeAttribute(attribute);
        }
      }
    }
  });
  for (const table of content?.querySelectorAll("table") ?? []) observer.observe(table);
  for (const [i, block] of [...(content?.querySelectorAll("pre") ?? [])].entries()) {
    names.set(block, `Code block ${i + 1}`);
    observer.observe(block);
  }
}
