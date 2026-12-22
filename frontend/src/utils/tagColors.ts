/**
 * @file tagColors.ts
 * @description Applies the user's own colors for the five Thunderbird labels (keys 1-5) to the document.
 * The theme stylesheets hold the default colors as `--tb-tag-N`; an inline value on the root replaces
 * a theme default, so the custom colors survive theme changes and need no theme edits.
 */

/** Keys of the five labels, in shortcut order. */
const TAG_KEYS = ['1', '2', '3', '4', '5'] as const

/** Accepted color shape: #rrggbb. */
const HEX_COLOR = /^#[0-9a-fA-F]{6}$/

/** Theme role that gives the default color of a label (used by the color picker). */
export function tagColorRole(key: string): string {
  switch (key) {
    case '1':
      return '--color-danger'
    case '2':
      return '--color-warn'
    case '3':
      return '--color-star'
    case '4':
      return '--color-ok'
    default:
      return '--color-link'
  }
}

/** True when the value is a #rrggbb color. */
export function isValidTagColor(value: unknown): value is string {
  return typeof value === 'string' && HEX_COLOR.test(value)
}

/**
 * Sets the custom label colors as root CSS variables. A label without a valid custom color
 * falls back to the theme default: the inline variable is removed.
 */
export function applyTagColors(colors: Record<string, string> | undefined | null): void {
  const root = document.documentElement
  for (const key of TAG_KEYS) {
    const name = `--tb-tag-${key}`
    const color = colors?.[`label${key}`]
    if (isValidTagColor(color)) root.style.setProperty(name, color)
    else root.style.removeProperty(name)
  }
}
