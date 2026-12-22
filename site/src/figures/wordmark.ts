/** Each letter's strokes, in steps: x from 0 to 2, and y from -1, an ascender's top, to 2. */
const LETTERS: Record<string, [number, number][]> = {
  c: [
    [2, 0],
    [0, 0],
    [0, 2],
    [2, 2],
  ],
  l: [
    [0, -1],
    [0, 2],
  ],
  a: [
    [0, 0],
    [2, 0],
    [2, 2],
    [0, 2],
    [0, 1],
    [2, 1],
  ],
  u: [
    [0, 0],
    [0, 2],
    [2, 2],
    [2, 0],
  ],
  d: [
    [2, -1],
    [2, 2],
    [0, 2],
    [0, 0],
    [2, 0],
  ],
  e: [
    [0, 1],
    [2, 1],
    [2, 0],
    [0, 0],
    [0, 2],
    [2, 2],
  ],
  s: [
    [2, 0],
    [0, 0],
    [0, 1],
    [2, 1],
    [2, 2],
    [0, 2],
  ],
};

export interface Wordmark {
  width: number;
  height: number;
  d: string;
}

/**
 * The word claudes, one stroke for each letter. A step is `x` pixels across and
 * `y` down, and `tail` runs the last letter's top stroke on.
 */
export function wordmark(x: number, y: number, tail = 0): Wordmark {
  let left = 0;
  let d = "";
  for (const letter of "claudes") {
    const [start, ...rest] = LETTERS[letter] ?? [];
    if (!start) continue;
    let [px, py] = start;
    d += `M${left + px * x + 0.5} ${(py + 1) * y + 0.5}`;
    for (const [nx, ny] of rest) {
      d += ny === py ? `H${left + nx * x + 0.5}` : `V${(ny + 1) * y + 0.5}`;
      [px, py] = [nx, ny];
    }
    left += (letter === "l" ? 1 : 3) * x;
  }
  const width = left - x;
  if (tail) d += `M${width} ${y + 0.5}H${width + tail}`;
  return { width: width + 1, height: 3 * y + 1, d };
}
