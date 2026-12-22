/** A path of a line figure. */
export interface Line {
  d: string;
  /** Draws it three pixels wide. */
  heavy?: boolean;
  /** Draws it in the accent, which always means an old version. */
  old?: boolean;
  /** Only horizontal and vertical strokes, which the page moves onto whole device pixels. */
  straight?: boolean;
}

/** Rounds a coordinate, to keep the markup small. */
export const round = (value: number): number => Math.round(value * 100) / 100;

export const range = (length: number): number[] => Array.from({ length }, (_, i) => i);

export function paths(lines: Line[]): string {
  return lines
    .map((line) => {
      const classes = [line.old && "old", line.straight && "straight", line.heavy && "heavy"];
      const names = classes.filter(Boolean).join(" ");
      return `<path${names && ` class="${names}"`} d="${line.d}"/>`;
    })
    .join("");
}
