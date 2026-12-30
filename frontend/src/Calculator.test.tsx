import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { StrictMode } from 'react'
import { Calculator } from './Calculator'

const fetchMock = vi.fn<typeof fetch>()

function setup() {
  render(
    <StrictMode>
      <Calculator />
    </StrictMode>,
  )
  return userEvent.setup()
}

const display = () => screen.getByRole('status')
const key = (name: string) => screen.getByRole('button', { name })

beforeEach(() => {
  fetchMock.mockReset()
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

test('calculates with clicks', async () => {
  fetchMock.mockImplementation(async () => Response.json({ result: 42 }))
  const user = setup()

  for (const name of ['6', 'Multiply', '7', 'Equals']) await user.click(key(name))

  await waitFor(() => expect(display()).toHaveTextContent('42'))
  expect(screen.getByText('6 × 7 =')).toBeInTheDocument()
  expect(JSON.parse(String(fetchMock.mock.lastCall?.[1]?.body))).toEqual({
    operands: [6, 7],
    operators: ['multiply'],
  })
})

test('calculates with the keyboard, even after a click', async () => {
  fetchMock.mockImplementation(async () => Response.json({ result: 10 }))
  const user = setup()

  await user.click(key('2'))
  await user.keyboard('0%50{Enter}')

  await waitFor(() => expect(display()).toHaveTextContent('10'))
  expect(screen.getByText('20 % of 50 =')).toBeInTheDocument()
})

test('Enter presses a key that was reached with Tab', async () => {
  const user = setup()
  key('7').focus()
  await user.keyboard('{Enter}')
  expect(display()).toHaveTextContent('7')
})

test('leaves browser shortcuts and unknown keys alone', async () => {
  const user = setup()
  await user.keyboard('{Control>}5{/Control}q')
  expect(display()).toHaveTextContent('0')
})

test('shows the error from the backend and recovers', async () => {
  fetchMock.mockImplementation(async () =>
    Response.json({ error: { code: 'x', message: 'cannot divide by zero' } }, { status: 422 }),
  )
  const user = setup()

  await user.keyboard('8/0=')
  await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('Cannot divide by zero'))

  await user.keyboard('4')
  expect(screen.getByRole('alert')).toBeEmptyDOMElement()
})

test('clear abandons a request that is still running', async () => {
  fetchMock.mockImplementation(() => new Promise(() => {}))
  const user = setup()

  await user.keyboard('2+3=')
  expect(screen.getByRole('region')).toHaveAttribute('aria-busy', 'true')

  await user.click(key('Clear'))
  expect(screen.getByRole('region')).toHaveAttribute('aria-busy', 'false')
  expect(fetchMock.mock.lastCall?.[1]?.signal?.aborted).toBe(true)
})
