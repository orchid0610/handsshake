/** Weights offered in Settings. JetBrains Mono ships all of them, so the bundled files cover each. */
export const FONT_WEIGHTS = [
  { value: 300, label: "Light" },
  { value: 400, label: "Regular" },
  { value: 500, label: "Medium" },
] as const;

/** Bold sits two steps above normal text, so it stays distinct at every weight. */
export function boldFor(weight: number): number {
  return Math.min(700, weight + 200);
}

/**
 * Make sure the browser has really loaded the font files for these weights.
 * xterm measures a character cell when a font is applied, so measuring before
 * the font is ready gives slightly wrong spacing that never fully recovers.
 */
export async function ensureFont(
  family: string,
  size: number,
  weights: number[],
): Promise<void> {
  try {
    await Promise.all(
      weights.map((w) => document.fonts.load(`${w} ${size}px ${family}`)),
    );
  } catch {
    /* a missing font just falls back down the stack */
  }
}
