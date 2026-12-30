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

/** A finished operand and the operator after it, such as "2 +". */
interface Term {
  operand: number
  operator: BinaryOperation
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
  /** The expression to the left of entry. The backend applies precedence. */
  terms: Term[]
  /** The last finished calculation, such as "2 + 3 =". */
  history: string
  /** What equals does to a fresh result: after "2 + 3 =" it adds 3 again. */
  repeat: Term | null
  /** The calculation the backend still has to answer. */
  pending: CalculationRequest | null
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
  terms: [],
  history: '',
  repeat: null,
  pending: null,
  error: null,
}

/** Pure: a calculation is only described, in `pending`; useCalculator sends it. */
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
        pending: { operation: 'sqrt', operands: [Number(current.entry)] },
      }
    case 'equals':
      return requestExpression(current)
    default:
      return state // a late response to a request that was cleared
  }
}

/** While a request is running, only its answer changes the state. */
function settle(state: State, request: CalculationRequest, action: Action): State {
  if (action.type === 'failed') {
    // Keep the expression so that the user can correct it.
    const phase = state.phase === 'awaiting' ? 'awaiting' : 'value'
    return { ...state, phase, pending: null, error: action.message }
  }
  if (action.type !== 'succeeded') return state

  const settled: State = { ...state, entry: String(action.result), phase: 'value', pending: null }
  if ('operation' in request) {
    const history = state.terms.length > 0 ? '' : `√${describe(request.operands[0])} =`
    return { ...settled, history, repeat: null }
  }
  const terms = request.operators.map((operator, i) => ({ operand: request.operands[i]!, operator }))
  const operand = request.operands.at(-1)!
  return {
    ...settled,
    terms: [],
    history: `${describeTerms(terms)} ${describe(operand)} =`,
    repeat: { operand, operator: request.operators.at(-1)! },
  }
}

function startEntry(state: State, entry: string): State {
  return { ...state, entry, phase: 'typing', history: '', repeat: null }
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
  return { ...state, entry, history: '', repeat: null }
}

/** Deletes the last thing entered, so a whole expression can be undone. */
function backspace(state: State): State {
  if (state.phase === 'typing') {
    const entry = state.entry.slice(0, -1)
    if (entry !== '' && entry !== '-') return { ...state, entry }
    if (state.terms.length === 0) return { ...state, entry: '0' }
  }
  const last = state.terms.at(-1)
  if (!last) return state // a finished result
  const entry = String(last.operand)
  if (state.phase !== 'awaiting') return { ...state, entry, phase: 'awaiting' }
  return { ...state, entry, phase: 'value', terms: state.terms.slice(0, -1) }
}

function chooseOperator(state: State, operator: BinaryOperation): State {
  const terms = state.phase === 'awaiting' ? state.terms.slice(0, -1) : state.terms
  return {
    ...state,
    phase: 'awaiting',
    terms: [...terms, { operand: Number(state.entry), operator }],
    history: '',
    repeat: null,
  }
}

function requestExpression(state: State): State {
  if (state.phase === 'awaiting') return state
  const entry = Number(state.entry)
  const { terms, repeat } = state
  if (terms.length > 0) {
    return {
      ...state,
      pending: {
        operands: [...terms.map(({ operand }) => operand), entry],
        operators: terms.map(({ operator }) => operator),
      },
    }
  }
  if (!repeat) return state
  return {
    ...state,
    pending: { operands: [entry, repeat.operand], operators: [repeat.operator] },
  }
}

function describe(operand: number): string {
  const text = formatNumber(operand)
  return operand < 0 ? `(${text})` : text
}

function describeTerms(terms: Term[]): string {
  return terms.map(({ operand, operator }) => `${describe(operand)} ${SYMBOLS[operator]}`).join(' ')
}

export function displayText({ phase, entry }: State): string {
  return phase === 'typing' ? formatEntry(entry) : formatNumber(Number(entry))
}

export function expressionText({ terms, history }: State): string {
  return terms.length > 0 ? describeTerms(terms) : history
}
