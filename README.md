# Calculator

A React + TypeScript calculator backed by a Go REST API. Every calculation runs on the backend; the frontend handles input and display.

It supports addition, subtraction, multiplication, division, powers, square roots and percentages.

## Quick start with Docker

```sh
docker build -t calculator .
docker run --rm -p 8080:8080 calculator
```

Open <http://localhost:8080>. One container serves both the API and the built frontend.

## Local development

You need Go 1.24+ and Node.js 22.22.2+.

```sh
# Terminal 1: API on http://localhost:8080
cd backend
go run ./cmd/server

# Terminal 2: frontend on http://localhost:5173
cd frontend
npm ci
npm run dev
```

The Vite dev server forwards `/api` to port 8080.

The backend reads two optional environment variables:

| Variable | Default | Purpose |
| --- | --- | --- |
| `PORT` | `8080` | Port to listen on. The dev proxy expects 8080. |
| `STATIC_DIR` | not set | Directory with the built frontend to serve next to the API |

## Tests and coverage

```sh
cd backend
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

cd frontend
npm run typecheck
npm run coverage        # HTML report in frontend/coverage
```

The latest results are in [docs/COVERAGE.md](docs/COVERAGE.md).

## API

### `POST /api/v1/calculate`

| `operation` | `operands` | Result |
| --- | --- | --- |
| `add` | `[a, b]` | a + b |
| `subtract` | `[a, b]` | a − b |
| `multiply` | `[a, b]` | a × b |
| `divide` | `[a, b]` | a ÷ b |
| `power` | `[a, b]` | a to the power of b |
| `percentage` | `[a, b]` | a percent of b |
| `sqrt` | `[a]` | square root of a |

```sh
curl -X POST http://localhost:8080/api/v1/calculate \
  -H 'Content-Type: application/json' \
  -d '{"operation":"divide","operands":[10,4]}'
# 200 {"result":2.5}

curl -X POST http://localhost:8080/api/v1/calculate \
  -H 'Content-Type: application/json' \
  -d '{"operation":"sqrt","operands":[9]}'
# 200 {"result":3}

curl -X POST http://localhost:8080/api/v1/calculate \
  -H 'Content-Type: application/json' \
  -d '{"operation":"divide","operands":[1,0]}'
# 422 {"error":{"code":"division_by_zero","message":"cannot divide by zero"}}
```

Errors always have a stable `code` for programs and a `message` for people.

| Status | Codes | Meaning |
| --- | --- | --- |
| 400 | `invalid_json`, `invalid_operands`, `unknown_operation` | The request is malformed |
| 404 | `not_found` | No such endpoint |
| 405 | `method_not_allowed` | Use `POST` |
| 413 | `body_too_large` | The body is over 1 KB |
| 422 | `division_by_zero`, `negative_root`, `undefined_result`, `overflow` | The request is valid but has no answer |

### `POST /api/v1/evaluate`

Evaluates an expression with standard operator precedence. `operators[i]` goes between `operands[i]` and `operands[i + 1]`, so there is always one operand more than there are operators. Every operation above except `sqrt` can be an operator. Errors are the same as for `calculate`.

```sh
# 2 + 3 × 4
curl -X POST http://localhost:8080/api/v1/evaluate \
  -H 'Content-Type: application/json' \
  -d '{"operands":[2,3,4],"operators":["add","multiply"]}'
# 200 {"result":14}
```

| Binds | Operators | Order among equals |
| --- | --- | --- |
| Tightest | `power` | right to left |
| | `multiply`, `divide`, `percentage` | left to right |
| Loosest | `add`, `subtract` | left to right |

### `GET /api/v1/health`

Returns `200 {"status":"ok"}`.

## Keyboard

Digits, `.`, `+`, `-`, `*`, `/`, `^` and `%` work as expected. `Enter` or `=` calculates, `Backspace` undoes the last thing entered, back to the start of the expression, and `Escape` clears. `r` is square root and `n` changes the sign.

## Project layout

```
backend/
  cmd/server/            starts and stops the HTTP server
  internal/api/          HTTP: decoding, status codes, error format
  internal/calculator/   arithmetic rules, with no knowledge of HTTP
frontend/src/
  calculatorState.ts     pure state machine for all key presses
  useCalculator.ts       connects the state machine to the API
  api.ts                 API client
  keys.ts                keypad layout and keyboard shortcuts
  Calculator.tsx         the component
```

## Design decisions

- **One endpoint per shape of request, not per operation.** All operations share the same validation, response and errors, so `calculate` covers every single operation. Adding one to the API takes one entry in the `operations` map.
- **Precedence lives in the backend.** The frontend collects the whole expression and sends it to `evaluate` when the user presses equals. The rules for order and arithmetic therefore exist once. `evaluate` is a separate endpoint so that `calculate` keeps working unchanged for existing clients.
- **Expressions are structured, not text.** Two arrays need no parser and leave no syntax errors to handle. The cost is that parentheses are not supported.
- **400 and 422 are separate.** A malformed request is a bug in the client. Dividing by zero is a valid request with no answer, and the user should see why.
- **The backend owns the math rules.** The frontend does not check for division by zero itself. It shows the message from the API, so the rule exists once. The keypad prevents malformed numbers, such as two decimal points or more than 12 digits.
- **Pure state machine in the frontend.** The reducer describes the request it needs, and one hook sends it. This makes the key-press rules testable without rendering or mocking. Clear aborts a running request, so a late answer cannot overwrite the display.
- **Decimal results without a decimal library.** The backend reads every number as an exact fraction (`math/big.Rat`) and rounds once, at the end. So `0.1 + 0.2` is `0.3` and `1 / 3 * 3` is `1`. Rounding results to a fixed number of digits would be shorter, but it leaves noise in `10 - 9.99` and cuts digits from very large numbers. The trade-off is speed: fractions are slower than floats and grow with the expression, which is one reason for the 1 KB limit on requests.
- **Standard library only in the backend.** Go's `net/http` covers a few endpoints without a framework.
- **One origin.** The Go server serves the frontend in Docker and Vite proxies in development, so no CORS setup is needed.

## Assumptions and limits

- `2 + 3 × 4` is 14, and `2 ^ 3 ^ 2` is 2 ^ 9 = 512.
- A sign belongs to its number: `−2 ^ 2` on the keypad is (−2) ^ 2 = 4.
- `20 % of 50` is 10. The percent key takes two numbers and binds like multiplication, so `100 + 20 % of 50` is 110.
- The square root key applies to the number on the display.
- Pressing equals again repeats the last operation: `2 + 3 =` gives 5, then 8, then 11.
- `0 ^ 0` is 1, following Go's `math.Pow`.
- Requests and results are 64-bit floats with 15 to 17 significant digits. `1 / 3` returns `0.3333333333333333`, and multiplying that by 3 in a second request returns `0.9999999999999999`. The display rounds to 12 significant digits and shows 1.
- Square roots, fractional powers and very long powers use floating point, so their last digits can be off.
- There is no authentication or rate limiting.

## AI usage

This project was built with Claude Code. The prompts are in [docs/PROMPTS.md](docs/PROMPTS.md).
