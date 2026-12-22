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

/** The width of the word in steps, from the first stroke to the last. */
export const WORD_STEPS = 18;

/**
 * The strokes of the word claudes, one for each letter. `place` turns steps
 * into pixels: across from the word's left edge, and down from its middle line.
 */
export function letters(place: (x: number, y: number) => [number, number]): string {
  let left = 0;
  let d = "";
  for (const letter of "claudes") {
    const points = LETTERS[letter] ?? [];
    points.forEach(([x, y], i) => {
      const [across, down] = place(left + x, y);
      const level = points[i - 1]?.[1] === y;
      d += i === 0 ? `M${across} ${down}` : level ? `H${across}` : `V${down}`;
    });
    left += letter === "l" ? 1 : 3;
  }
  return d;
}

export interface Wordmark {
  width: number;
  height: number;
  d: string;
}

/**
 * The word at a fixed size. A step is `x` pixels across and `y` down, and
 * `tail` runs the last letter's top stroke on.
 */
export function wordmark(x: number, y: number, tail = 0): Wordmark {
  const width = WORD_STEPS * x;
  let d = letters((px, py) => [px * x + 0.5, (py + 1) * y + 0.5]);
  if (tail) d += `M${width} ${y + 0.5}H${width + tail}`;
  return { width: width + 1, height: 3 * y + 1, d };
}
