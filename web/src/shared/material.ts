/** The window shows the main window's material (macOS): a page tints it rather than covers it. */
export const material = new URLSearchParams(location.search).has("material");

/** The compose page shows inside the main window (compose.html?inline): its background stays clear. */
export const inline = new URLSearchParams(location.search).has("inline");
