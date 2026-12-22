import { readRepoFile } from "../pages.ts";

const readme = readRepoFile("README.md");

/**
 * The lines the README shows for a command, from the command itself to the
 * next one or the end of its code block. The landing page shows the README's
 * output, never a copy of it.
 */
export function output(command: string): string[] {
  for (const [, block = ""] of readme.matchAll(/^```console\n([\s\S]*?)^```$/gm)) {
    const lines = block.trimEnd().split("\n");
    const start = lines.indexOf(`$ ${command}`);
    if (start === -1) continue;
    const length = lines.slice(start + 1).findIndex((line) => line.startsWith("$ "));
    const found = length === -1 ? lines.slice(start) : lines.slice(start, start + 1 + length);
    while (found.at(-1) === "") found.pop();
    return found;
  }
  throw new Error(`README.md shows no output for "${command}"`);
}

/** Returns the text once it's sure the README has it, so the page can't drift from it. */
export function fromReadme(text: string): string {
  if (!readme.includes(text)) throw new Error(`README.md no longer has "${text}"`);
  return text;
}
