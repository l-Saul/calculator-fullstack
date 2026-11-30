/**
 * Text that can still grow into a number the validator accepts: an optional
 * sign, digits with at most one decimal point, and an exponent only after a
 * digit, as in 1e-5. The empty text and a lone sign or point also match.
 */
const NUMBER_PREFIX = /^[+-]?((\d+\.?\d*|\.\d+)(e[+-]?\d*)?|\.)?$/i

/**
 * Returns the text a number field keeps after an edit. Spaces are dropped and
 * a comma becomes a decimal point, because the number pad of comma locales,
 * such as Brazilian Portuguese, has no point key. An edit that can never
 * become a number, such as a letter or a second point, is ignored.
 */
export function acceptEdit(previous: string, edited: string): string {
  const text = edited.replace(/\s/g, '').replaceAll(',', '.')
  return NUMBER_PREFIX.test(text) ? text : previous
}

/** Flips the sign of the text in a number field, for phone number pads that have no minus key. */
export function toggleSign(text: string): string {
  if (text.startsWith('-')) {
    return text.slice(1)
  }
  return `-${text.startsWith('+') ? text.slice(1) : text}`
}
