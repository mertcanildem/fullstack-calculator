import { formatEntry, formatNumber } from './format'

test.each([
  [0, '0'],
  [0.1 + 0.2, '0.3'],
  [1234567.891, '1,234,567.891'],
  [-5, '−5'],
  [999999999999, '999,999,999,999'],
  [1e12, '1e12'],
  [1.5e21, '1.5e21'],
  [1e100, '1e100'],
  [0.00000015, '1.5e−7'],
  [1 / 3, '0.333333333333'],
])('formats the number %s as %s', (value, expected) => {
  expect(formatNumber(value)).toBe(expected)
})

test.each([
  ['0', '0'],
  ['1.', '1.'],
  ['0.00', '0.00'],
  ['-1234.5000', '−1,234.5000'],
])('formats the entry %s as %s', (entry, expected) => {
  expect(formatEntry(entry)).toBe(expected)
})
