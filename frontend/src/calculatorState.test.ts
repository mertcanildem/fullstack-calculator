import {
  displayText,
  expressionText,
  initialState,
  reducer,
  type Action,
  type State,
} from './calculatorState'
import { KEYS } from './keys'

/** Presses keys by their keyboard shortcut: press("2+3="). */
function press(shortcuts: string, state: State = initialState): State {
  return [...shortcuts].reduce((current, shortcut) => {
    const key = KEYS.find(({ shortcuts }) => shortcuts.includes(shortcut))
    if (!key) throw new Error(`no key for "${shortcut}"`)
    return reducer(current, key.action)
  }, state)
}

const send = (state: State, action: Action) => reducer(state, action)
const succeed = (state: State, result: number) => send(state, { type: 'succeeded', result })
const fail = (state: State, message = 'nope') => send(state, { type: 'failed', message })
const backspace = (state: State) => send(state, { type: 'backspace' })

describe('typing', () => {
  test.each([
    ['007', '7'],
    ['1234', '1,234'],
    ['1.5', '1.5'],
    ['1.2.3', '1.23'],
    ['.5', '0.5'],
    ['1234567890123', '123,456,789,012'],
    ['5n', '−5'],
    ['5nn', '5'],
    ['n5', '−5'],
  ])('%s shows %s', (keys, expected) => {
    expect(displayText(press(keys))).toBe(expected)
  })

  test('backspace removes one digit at a time and stops at zero', () => {
    let state = backspace(press('12'))
    expect(displayText(state)).toBe('1')
    state = backspace(backspace(state))
    expect(displayText(state)).toBe('0')
    expect(displayText(backspace(press('5n')))).toBe('0')
  })

  test('backspace leaves a result alone', () => {
    expect(displayText(backspace(succeed(press('20+3='), 23)))).toBe('23')
  })
})

describe('calculating', () => {
  test('equals requests the calculation and shows the answer', () => {
    let state = press('2+3=')
    expect(state.pending).toEqual({
      request: { operation: 'add', operands: [2, 3] },
      next: null,
    })
    state = succeed(state, 5)
    expect(state.pending).toBeNull()
    expect(displayText(state)).toBe('5')
    expect(expressionText(state)).toBe('2 + 3 =')
  })

  test('an operator after a full expression continues from its result', () => {
    let state = succeed(press('2+3*'), 5)
    expect(expressionText(state)).toBe('5 ×')
    state = press('4=', state)
    expect(state.pending?.request).toEqual({ operation: 'multiply', operands: [5, 4] })
  })

  test('a result keeps full precision for the next calculation', () => {
    const state = press('*3=', succeed(press('.1+.2='), 0.1 + 0.2))
    expect(state.pending?.request.operands).toEqual([0.1 + 0.2, 3])
  })

  test('choosing another operator replaces the first', () => {
    expect(press('6+-*2=').pending?.request).toEqual({ operation: 'multiply', operands: [6, 2] })
  })

  test('the right operand can be negative', () => {
    const state = press('5*n3=')
    expect(state.pending?.request.operands).toEqual([5, -3])
    expect(expressionText(succeed(state, -15))).toBe('5 × (−3) =')
  })

  test('square root applies to the number on the display', () => {
    const state = succeed(press('9r'), 3)
    expect(displayText(state)).toBe('3')
    expect(expressionText(state)).toBe('√9 =')
  })

  test('square root works on the right operand', () => {
    const state = press('=', succeed(press('9+16r'), 4))
    expect(state.pending?.request).toEqual({ operation: 'add', operands: [9, 4] })
  })

  test('typing after a result starts over', () => {
    const state = press('7', succeed(press('2+3='), 5))
    expect(displayText(state)).toBe('7')
    expect(expressionText(state)).toBe('')
  })

  test('changing the sign of a result keeps it usable', () => {
    const state = press('n+1=', succeed(press('2+3='), 5))
    expect(state.pending?.request.operands).toEqual([-5, 1])
  })

  test.each(['=', '5=', '5+='])('%s requests nothing', (keys) => {
    expect(press(keys).pending).toBeNull()
  })
})

describe('waiting and failing', () => {
  test('keys are ignored while a request runs', () => {
    const state = press('2+3=')
    expect(press('9*', state)).toBe(state)
  })

  test('clear cancels a request, and its late answer is ignored', () => {
    const state = send(press('2+3='), { type: 'clear' })
    expect(state).toEqual(initialState)
    expect(succeed(state, 5)).toEqual(initialState)
  })

  test('after an error the right operand can be corrected', () => {
    let state = fail(press('8/0='), 'Cannot divide by zero')
    expect(state.error).toBe('Cannot divide by zero')
    expect(expressionText(state)).toBe('8 ÷')

    state = press('2=', state)
    expect(state.error).toBeNull()
    expect(state.pending?.request).toEqual({ operation: 'divide', operands: [8, 2] })
  })

  test('equals retries after an error', () => {
    const state = press('2+3=')
    expect(press('=', fail(state)).pending).toEqual(state.pending)
  })

  test('a failed square root right after an operator still awaits an operand', () => {
    const state = fail(press('9n+r'))
    expect(press('=', state).pending).toBeNull()
  })
})
