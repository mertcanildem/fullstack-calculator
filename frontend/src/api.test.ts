import { calculate, type CalculationRequest } from './api'

const request: CalculationRequest = { operands: [2, 3], operators: ['add'] }
const never = new AbortController().signal

function mockFetch(implementation: () => Promise<Response>) {
  const mock = vi.fn<typeof fetch>(implementation)
  vi.stubGlobal('fetch', mock)
  return mock
}

afterEach(() => vi.unstubAllGlobals())

test.each<[string, CalculationRequest]>([
  ['/api/v1/evaluate', request],
  ['/api/v1/calculate', { operation: 'sqrt', operands: [9] }],
])('posts to %s and returns the result', async (expectedUrl, request) => {
  const mock = mockFetch(async () => Response.json({ result: 5 }))

  await expect(calculate(request, never)).resolves.toBe(5)

  const [url, init] = mock.mock.calls[0]!
  expect(url).toBe(expectedUrl)
  expect(init?.method).toBe('POST')
  expect(JSON.parse(String(init?.body))).toEqual(request)
})

test('rejects with the message of an API error', async () => {
  mockFetch(async () =>
    Response.json(
      { error: { code: 'division_by_zero', message: 'cannot divide by zero' } },
      { status: 422 },
    ),
  )
  await expect(calculate(request, never)).rejects.toThrow('Cannot divide by zero')
})

test.each<[string, () => Promise<Response>]>([
  ['the network fails', () => Promise.reject(new TypeError('Failed to fetch'))],
  ['the body is not JSON', async () => new Response('Bad gateway', { status: 502 })],
  ['the body is null', async () => Response.json(null)],
  ['the result is not a number', async () => Response.json({ result: '5' })],
])('reports the service as unreachable when %s', async (_, implementation) => {
  mockFetch(implementation)
  await expect(calculate(request, never)).rejects.toThrow('Cannot reach the calculator service')
})
