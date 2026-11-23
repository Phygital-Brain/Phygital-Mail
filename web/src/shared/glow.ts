/** Where a page sits in the main window and the window's size, in CSS pixels (webui.PageGlow). */
export type GlowPlace = { x: number; y: number; w: number; h: number };

/**
 * The window's backdrop (app.backdrop: the base, the window glass, a glow from the bottom left
 * corner and one from the top right) as a page's background, lined up with the window's own by
 * where the page sits: the window's drawing does not show through a web view, so a page on the
 * window's glow (an inline compose, a reader body) paints it itself.
 */
export function glowStyle({ x, y, w, h }: GlowPlace): {
  backgroundColor: string;
  backgroundImage: string;
} {
  return {
    backgroundColor: "var(--aurora-base)",
    backgroundImage: [
      `radial-gradient(circle 480px at ${w - x}px ${-y}px, var(--glow-b), var(--glow-b-end))`,
      `radial-gradient(circle 540px at ${-x}px ${h - y}px, var(--glow-a), var(--glow-a-end))`,
      "linear-gradient(var(--aurora-glass), var(--aurora-glass))",
    ].join(", "),
  };
}
