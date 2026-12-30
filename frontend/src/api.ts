export type BinaryOperation =
  | 'add'
  | 'subtract'
  | 'multiply'
  | 'divide'
  | 'power'
  | 'percentage'

/** An infix expression: 2 + 3 × 4 is [2, 3, 4] with ['add', 'multiply'] between them. */
export interface Expression {
  operands: number[]
  operators: BinaryOperation[]
}

export interface SquareRoot {
  operation: 'sqrt'
  operands: [number]
}

export type CalculationRequest = Expression | SquareRoot

const TIMEOUT_MS = 8000
const UNREACHABLE = 'Cannot reach the calculator service. Try again.'

/** Runs one calculation on the backend. Rejects with a message fit for display. */
export async function calculate(
  request: CalculationRequest,
  signal: AbortSignal,
): Promise<number> {
  const url = 'operators' in request ? '/api/v1/evaluate' : '/api/v1/calculate'
  let response: Response
  let body: unknown
  try {
    response = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(request),
      signal: AbortSignal.any([signal, AbortSignal.timeout(TIMEOUT_MS)]),
    })
    body = await response.json()
  } catch {
    // Network failure, timeout, or a proxy answering with something but JSON.
    throw new Error(UNREACHABLE)
  }

  const { result, error } = (body ?? {}) as {
    result?: unknown
    error?: { message?: unknown }
  }
  if (response.ok && typeof result === 'number') return result
  if (typeof error?.message === 'string') throw new Error(capitalize(error.message))
  throw new Error(UNREACHABLE)
}

function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1)
}
