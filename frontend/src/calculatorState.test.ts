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

  test('backspace undoes a whole expression', () => {
    let state = press('8/2+5')
    const steps = Array.from({ length: 5 }, () => {
      state = backspace(state)
      return [expressionText(state), displayText(state)]
    })
    expect(steps).toEqual([
      ['8 ÷ 2 +', '2'],
      ['8 ÷', '2'],
      ['8 ÷', '8'],
      ['', '8'],
      ['', '8'],
    ])
  })

  test('backspace leaves a result alone', () => {
    expect(displayText(backspace(succeed(press('20+3='), 23)))).toBe('23')
  })
})

describe('calculating', () => {
  test('equals requests the calculation and shows the answer', () => {
    let state = press('2+3=')
    expect(state.pending).toEqual({ operands: [2, 3], operators: ['add'] })
    state = succeed(state, 5)
    expect(state.pending).toBeNull()
    expect(displayText(state)).toBe('5')
    expect(expressionText(state)).toBe('2 + 3 =')
  })

  test('the whole expression goes to the backend, which applies precedence', () => {
    let state = press('2+3*4')
    expect(state.pending).toBeNull()
    expect(expressionText(state)).toBe('2 + 3 ×')
    state = press('=', state)
    expect(state.pending).toEqual({ operands: [2, 3, 4], operators: ['add', 'multiply'] })
    expect(expressionText(succeed(state, 14))).toBe('2 + 3 × 4 =')
  })

  test('an operator after a result continues from it', () => {
    const state = press('*4=', succeed(press('2+3='), 5))
    expect(state.pending).toEqual({ operands: [5, 4], operators: ['multiply'] })
  })

  test('equals after a result repeats the last operation', () => {
    let state = press('=', succeed(press('2+3*4='), 14))
    expect(state.pending).toEqual({ operands: [14, 4], operators: ['multiply'] })
    state = succeed(state, 56)
    expect(expressionText(state)).toBe('14 × 4 =')
    expect(press('=', state).pending).toEqual({ operands: [56, 4], operators: ['multiply'] })
  })

  test('typing, changing the sign or taking a root ends the repetition', () => {
    const result = succeed(press('2+3='), 5)
    expect(press('7=', result).pending).toBeNull()
    expect(press('n=', result).pending).toBeNull()
    expect(press('=', succeed(press('r', result), 2.236)).pending).toBeNull()
  })

  test('a result keeps full precision for the next calculation', () => {
    const state = press('*3=', succeed(press('1/3='), 1 / 3))
    expect(state.pending?.operands).toEqual([1 / 3, 3])
  })

  test('choosing another operator replaces the first', () => {
    expect(press('6+-*2=').pending).toEqual({ operands: [6, 2], operators: ['multiply'] })
    expect(press('1+6+*2=').pending).toEqual({ operands: [1, 6, 2], operators: ['add', 'multiply'] })
  })

  test('an operand can be negative', () => {
    const state = press('5*n3=')
    expect(state.pending?.operands).toEqual([5, -3])
    expect(expressionText(succeed(state, -15))).toBe('5 × (−3) =')
  })

  test('square root applies to the number on the display', () => {
    const state = succeed(press('9r'), 3)
    expect(displayText(state)).toBe('3')
    expect(expressionText(state)).toBe('√9 =')
  })

  test('square root works on the right operand', () => {
    const state = press('=', succeed(press('9+16r'), 4))
    expect(state.pending).toEqual({ operands: [9, 4], operators: ['add'] })
  })

  test('typing after a result starts over', () => {
    const state = press('7', succeed(press('2+3='), 5))
    expect(displayText(state)).toBe('7')
    expect(expressionText(state)).toBe('')
  })

  test('changing the sign of a result keeps it usable', () => {
    const state = press('n+1=', succeed(press('2+3='), 5))
    expect(state.pending?.operands).toEqual([-5, 1])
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

  test('after an error the last operand can be corrected', () => {
    let state = fail(press('8/0='), 'Cannot divide by zero')
    expect(state.error).toBe('Cannot divide by zero')
    expect(expressionText(state)).toBe('8 ÷')

    state = press('2=', state)
    expect(state.error).toBeNull()
    expect(state.pending).toEqual({ operands: [8, 2], operators: ['divide'] })
  })

  test('after an error an earlier operand can be corrected with backspace', () => {
    let state = fail(press('8/0+2='), 'Cannot divide by zero')
    expect(expressionText(state)).toBe('8 ÷ 0 +')

    state = backspace(backspace(state)) // removes 2, then +
    state = press('4+2=', state)
    expect(state.pending).toEqual({ operands: [8, 4, 2], operators: ['divide', 'add'] })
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
