import type { Action } from './calculatorState'

export interface Key {
  face: string
  label: string
  action: Action
  kind: 'digit' | 'function' | 'operator' | 'clear' | 'equals'
  /** Values of KeyboardEvent.key that trigger this key. */
  shortcuts: string[]
}

const digit = (d: string): Key => ({
  face: d,
  label: d,
  action: { type: 'digit', digit: d },
  kind: 'digit',
  shortcuts: [d],
})

/** Every key, in reading order. The first two span two of the four columns. */
export const KEYS: Key[] = [
  { face: 'AC', label: 'Clear', action: { type: 'clear' }, kind: 'clear', shortcuts: ['Escape', 'Delete'] },
  { face: '⌫', label: 'Backspace', action: { type: 'backspace' }, kind: 'function', shortcuts: ['Backspace'] },

  { face: '√', label: 'Square root', action: { type: 'sqrt' }, kind: 'function', shortcuts: ['r'] },
  { face: 'xʸ', label: 'Power', action: { type: 'operator', operator: 'power' }, kind: 'function', shortcuts: ['^'] },
  { face: '% of', label: 'Percent of', action: { type: 'operator', operator: 'percentage' }, kind: 'function', shortcuts: ['%'] },
  { face: '÷', label: 'Divide', action: { type: 'operator', operator: 'divide' }, kind: 'operator', shortcuts: ['/'] },

  digit('7'),
  digit('8'),
  digit('9'),
  { face: '×', label: 'Multiply', action: { type: 'operator', operator: 'multiply' }, kind: 'operator', shortcuts: ['*'] },

  digit('4'),
  digit('5'),
  digit('6'),
  { face: '−', label: 'Subtract', action: { type: 'operator', operator: 'subtract' }, kind: 'operator', shortcuts: ['-'] },

  digit('1'),
  digit('2'),
  digit('3'),
  { face: '+', label: 'Add', action: { type: 'operator', operator: 'add' }, kind: 'operator', shortcuts: ['+'] },

  { face: '±', label: 'Change sign', action: { type: 'negate' }, kind: 'digit', shortcuts: ['n'] },
  digit('0'),
  { face: '.', label: 'Decimal point', action: { type: 'decimal' }, kind: 'digit', shortcuts: ['.', ','] },
  { face: '=', label: 'Equals', action: { type: 'equals' }, kind: 'equals', shortcuts: ['=', 'Enter'] },
]
