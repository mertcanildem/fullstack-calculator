import type { BinaryOperation, CalculationRequest } from './api'
import { formatEntry, formatNumber } from './format'

export const SYMBOLS: Record<BinaryOperation, string> = {
  add: '+',
  subtract: '−',
  multiply: '×',
  divide: '÷',
  power: '^',
  percentage: '% of',
}

const MAX_DIGITS = 12

/** A calculation the backend still has to answer. */
export interface Pending {
  request: CalculationRequest
  /** Operator to continue with once the result is in, as in "2 + 3 ×". */
  next: BinaryOperation | null
}

export interface State {
  /** The number on the display, as text so that "1." and "0.0" can be typed. */
  entry: string
  /**
   * typing:   the user is entering digits
   * value:    entry is a finished number; the next digit starts a new one
   * awaiting: an operator was just chosen and its right operand is missing
   */
  phase: 'typing' | 'value' | 'awaiting'
  left: number | null
  operator: BinaryOperation | null
  /** The last finished calculation, such as "2 + 3 =". */
  history: string
  pending: Pending | null
  error: string | null
}

export type Action =
  | { type: 'digit'; digit: string }
  | { type: 'decimal' }
  | { type: 'negate' }
  | { type: 'backspace' }
  | { type: 'clear' }
  | { type: 'operator'; operator: BinaryOperation }
  | { type: 'sqrt' }
  | { type: 'equals' }
  | { type: 'succeeded'; result: number }
  | { type: 'failed'; message: string }

export const initialState: State = {
  entry: '0',
  phase: 'value',
  left: null,
  operator: null,
  history: '',
  pending: null,
  error: null,
}

/** Pure: a calculation is only described in `pending`; useCalculator sends it. */
export function reducer(state: State, action: Action): State {
  if (action.type === 'clear') return initialState
  if (state.pending) return settle(state, state.pending, action)

  const current = { ...state, error: null }
  switch (action.type) {
    case 'digit':
      return typeDigit(current, action.digit)
    case 'decimal':
      if (current.phase !== 'typing') return startEntry(current, '0.')
      return current.entry.includes('.') ? current : { ...current, entry: `${current.entry}.` }
    case 'negate':
      return negate(current)
    case 'backspace':
      return backspace(current)
    case 'operator':
      return chooseOperator(current, action.operator)
    case 'sqrt':
      return {
        ...current,
        pending: { request: { operation: 'sqrt', operands: [Number(current.entry)] }, next: null },
      }
    case 'equals':
      return requestBinary(current, null)
    default:
      return state // a late response to a request that was cleared
  }
}

/** While a request is running, only its answer changes the state. */
function settle(state: State, { request, next }: Pending, action: Action): State {
  if (action.type === 'failed') {
    // Keep the operator and left operand so the user can correct the right one.
    const phase = state.phase === 'awaiting' ? 'awaiting' : 'value'
    return { ...state, phase, pending: null, error: action.message }
  }
  if (action.type !== 'succeeded') return state

  const settled = { ...state, entry: String(action.result), pending: null }
  if (request.operation === 'sqrt') {
    const history = state.operator ? '' : `√${describe(request.operands[0])} =`
    return { ...settled, phase: 'value', history }
  }
  if (next) return { ...settled, phase: 'awaiting', left: action.result, operator: next }
  const [left, right] = request.operands
  return {
    ...settled,
    phase: 'value',
    left: null,
    operator: null,
    history: `${describe(left)} ${SYMBOLS[request.operation]} ${describe(right)} =`,
  }
}

function startEntry(state: State, entry: string): State {
  return { ...state, entry, phase: 'typing', history: '' }
}

function typeDigit(state: State, digit: string): State {
  if (state.phase !== 'typing') return startEntry(state, digit)
  if (state.entry === '0' || state.entry === '-0') {
    return { ...state, entry: state.entry.replace('0', digit) }
  }
  if (state.entry.replace(/\D/g, '').length >= MAX_DIGITS) return state
  return { ...state, entry: state.entry + digit }
}

function negate(state: State): State {
  // With no number of its own yet, the key starts a negative one: "5 × −…".
  if (state.phase === 'awaiting' || state.entry === '0') return startEntry(state, '-0')
  const entry = state.entry.startsWith('-') ? state.entry.slice(1) : `-${state.entry}`
  return { ...state, entry, history: '' }
}

function backspace(state: State): State {
  if (state.phase !== 'typing') return state
  const entry = state.entry.slice(0, -1)
  return { ...state, entry: entry === '' || entry === '-' ? '0' : entry }
}

function chooseOperator(state: State, operator: BinaryOperation): State {
  if (state.phase === 'awaiting') return { ...state, operator }
  if (state.operator) return requestBinary(state, operator)
  return { ...state, phase: 'awaiting', left: Number(state.entry), operator, history: '' }
}

function requestBinary(state: State, next: BinaryOperation | null): State {
  if (state.left === null || !state.operator || state.phase === 'awaiting') return state
  const operands = [state.left, Number(state.entry)]
  return { ...state, pending: { request: { operation: state.operator, operands }, next } }
}

function describe(operand = 0): string {
  const text = formatNumber(operand)
  return operand < 0 ? `(${text})` : text
}

export function displayText({ phase, entry }: State): string {
  return phase === 'typing' ? formatEntry(entry) : formatNumber(Number(entry))
}

export function expressionText({ left, operator, history }: State): string {
  return left !== null && operator ? `${describe(left)} ${SYMBOLS[operator]}` : history
}
