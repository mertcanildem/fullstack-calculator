import { calculate } from './api'

const request = { operation: 'add' as const, operands: [2, 3] }
const never = new AbortController().signal

function mockFetch(implementation: () => Promise<Response>) {
  const mock = vi.fn<typeof fetch>(implementation)
  vi.stubGlobal('fetch', mock)
  return mock
}

afterEach(() => vi.unstubAllGlobals())

test('posts the request and returns the result', async () => {
  const mock = mockFetch(async () => Response.json({ result: 5 }))

  await expect(calculate(request, never)).resolves.toBe(5)

  const [url, init] = mock.mock.calls[0]!
  expect(url).toBe('/api/v1/calculate')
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
