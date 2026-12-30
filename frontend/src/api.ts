export type BinaryOperation =
  | 'add'
  | 'subtract'
  | 'multiply'
  | 'divide'
  | 'power'
  | 'percentage'

export interface CalculationRequest {
  operation: BinaryOperation | 'sqrt'
  operands: number[]
}

const TIMEOUT_MS = 8000
const UNREACHABLE = 'Cannot reach the calculator service. Try again.'

/** Runs one calculation on the backend. Rejects with a message fit for display. */
export async function calculate(
  request: CalculationRequest,
  signal: AbortSignal,
): Promise<number> {
  let response: Response
  let body: unknown
  try {
    response = await fetch('/api/v1/calculate', {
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
