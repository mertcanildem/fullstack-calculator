# AI usage and prompts

I built this project with Claude Code (Claude Opus 5.6), which wrote the code, tests and documentation.

1. **Build:** I gave it the full assignment brief and it built the first version.
2. **Review:** I asked whether the result met the brief, and why.
3. **Improve:** Claude suggested three improvements. I approved them, and each became its own prompt.

Each step below lists the prompt, the result and what was checked. Claude ran all the checks listed here.

## 1. Build

**Prompt:** the assignment brief, pasted in full.

<details>
<summary>Show the brief</summary>

> Objective
> Build a full-stack calculator application with a React frontend and a backend microservice. The frontend should consume the backend API to perform basic and advanced arithmetic operations. Focus on clean design, maintainable code, and testable architecture.Requirements
> Functional
> Operations:
>
> * Addition, Subtraction, Multiplication, Division
> * Optional: Exponentiation, Square Root, Percentage
>
> Frontend (React):
>
> * Intuitive UI for entering input and displaying results
> * Input validation and error handling
> * Responsive design (basic mobile support)
>
> Backend (REST API):
>
> * Expose endpoints for calculator operations
> * Validate input and handle edge cases (division by zero, invalid data)
> * Return results in JSON format
>
> Non-Functional
>
> * Clean, readable, and idiomatic code (frontend and backend)
> * Unit tests covering key functionality for both layers
> * Documentation: setup instructions, API usage, and design rationale
> * Optional: Dockerfile for full-stack deployment
>
> Constraints
>
> * Frontend: React (TypeScript preferred)
> * Backend: Go is perferred
>
> Deliverables
>
> 1. Git repository with frontend and backend code
> 2. README with setup instructions, API examples, and design decisions
> 3. Unit tests and coverage report
> 4. Optional: Dockerfile to run frontend + backend together
>
> Instructions
>
> 1. Use any AI tooling you would like
> 2. Spend ~2–4 hours on this assignment. Prioritize correctness, clarity, and maintainability over extra features.
> 3. Push your solution to GitHub, GitLab, or another Git repository.
> 4. Share the repository link with us for evaluation.
> 5. Share any prompts that you used in your work
> 6. Make sure your README includes:
>    * Setup instructions
>    * How to run the frontend and backend
>    * Examples of API calls (if using REST)
>    * Design decisions or assumptions

</details>

**Result:** Go API, React frontend, unit tests, Dockerfile and README ([`67a8272`](https://github.com/mertcanildem/fullstack-calculator/commit/67a8272)).

**Checked:** Unit tests for both layers, then 14 calculations in a real browser against the Docker container, including division by zero. The layout was checked at phone size.

## 2. Review

**Prompt:** translated from Turkish.

> But does this meet what they asked for, and if it does, could you please explain why?

**Result:** Every requirement was compared with the code. All were met except delivery, because the code was not on GitHub yet. The review also named two weak points: the server startup code had no tests, and the API returned `0.30000000000000004` for `0.1 + 0.2`.

## 3. Improve

Two improvements address the weak points from the review. The third, operator precedence, replaced the original left-to-right evaluation. Claude drafted these prompts at my request, and I approved the work.

### Server startup tests

**Prompt:**

> Add unit tests for the server startup code in cmd/server. Cover configuration defaults and overrides, a failed listen, and graceful shutdown. Refactor only where needed to make it testable, keep to the standard library, and don't change runtime behaviour. Done when all tests pass and the coverage report is regenerated.

**Result:** Startup is split into small functions that can be tested ([`534b604`](https://github.com/mertcanildem/fullstack-calculator/commit/534b604)). With all three improvements in place, backend coverage went from 81% to 96%.

**Checked:** Tests cover the default and custom settings, a failed start, and a shutdown that lets a running request finish.

### Operator precedence

**Prompt:**

> Support standard operator precedence in the calculator, so that 2 + 3 × 4 gives 14. Exponentiation binds tighter than multiplication and division, which bind tighter than addition and subtraction. Keep all arithmetic in the Go backend and keep the existing endpoint backward compatible. Test mixed precedence, chained operators, repeated equals, and division by zero in the middle of an expression. Update the README's design decisions.

**Result:** A new `evaluate` endpoint takes a whole expression. The `calculate` endpoint still works as before ([`efbcc29`](https://github.com/mertcanildem/fullstack-calculator/commit/efbcc29)).

**Checked:** Tests cover every case named in the prompt.

### Decimal noise

**Prompt:**

> Remove binary floating-point noise from API results, so that 0.1 + 0.2 returns 0.3. Choose the simplest approach that doesn't damage very large or very small values, and explain the trade-off in the README. Add tests for decimal noise, very large and very small numbers, and repeating decimals such as 1 / 3.

**Result:** The backend calculates with exact fractions and rounds once, at the end ([`a4aa2da`](https://github.com/mertcanildem/fullstack-calculator/commit/a4aa2da)). Rounding to a fixed number of digits was rejected because it left noise in `10 - 9.99`.

**Checked:** Tests compare results exactly, from the smallest to the largest 64-bit number. Timing long expressions showed that one 4 KB request could take 2 seconds, so requests are now limited to 1 KB.

### After all three

**Checked:** All tests again on a fresh clone from GitHub, and the new behaviour in a real browser against the Docker container.
