export const round = (value: number) => Math.round(value * 1e5) / 1e5;

/** Moves strokes onto whole device pixels, so they stay sharp at any display scale. */
export class Pixels {
  readonly ratio = window.devicePixelRatio || 1;
  /** The thinnest line, in CSS pixels. */
  readonly thin = Math.max(1, Math.round(this.ratio - 0.01)) / this.ratio;

  /** A whole number of device pixels close to `width`. */
  whole(width: number): number {
    return round(Math.round(width * this.ratio) / this.ratio);
  }

  /** The nearest place for the middle of a stroke whose edges fall on device pixels. */
  snap(value: number, width = this.thin): number {
    const n = Math.round(width * this.ratio);
    return round((Math.round(value * this.ratio - n / 2) + n / 2) / this.ratio);
  }
}
