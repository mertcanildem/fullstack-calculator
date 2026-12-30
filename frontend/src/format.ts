/**
 * Formats a number for the display. Twelve significant digits hide binary
 * floating-point noise (0.1 + 0.2) and always fit on screen.
 */
export function formatNumber(value: number): string {
  const rounded = Number(value.toPrecision(12))
  const size = Math.abs(rounded)
  if (size !== 0 && (size >= 1e12 || size < 1e-6)) {
    return tidy(rounded.toExponential(8).replace(/\.?0+e/, 'e').replace('e+', 'e'))
  }
  return tidy(rounded.toLocaleString('en-US', { maximumSignificantDigits: 12 }))
}

/** Groups thousands while the user is still typing, keeping "1." and "1.50" as typed. */
export function formatEntry(entry: string): string {
  const [whole = '', fraction] = entry.split('.')
  const grouped = whole.replace(/\B(?=(\d{3})+$)/g, ',')
  return tidy(fraction === undefined ? grouped : `${grouped}.${fraction}`)
}

function tidy(text: string): string {
  return text.replaceAll('-', '−')
}
