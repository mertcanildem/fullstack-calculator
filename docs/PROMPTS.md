# Prompts

Tool: Claude Code (Claude Opus 5.6), which wrote the code, tests and documentation.

## Original build

The assignment brief, pasted unchanged by Mert.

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

## Improvements

Claude suggested three improvements after the original build. Mert approved the work and asked Claude to write the prompts. Claude drafted the three prompts below and then worked from them. They are word for word.

### 1. Server startup tests

> Add unit tests for the server startup code in cmd/server. Cover configuration defaults and overrides, a failed listen, and graceful shutdown. Refactor only where needed to make it testable, keep to the standard library, and don't change runtime behaviour. Done when all tests pass and the coverage report is regenerated.

### 2. Operator precedence

> Support standard operator precedence in the calculator, so that 2 + 3 × 4 gives 14. Exponentiation binds tighter than multiplication and division, which bind tighter than addition and subtraction. Keep all arithmetic in the Go backend and keep the existing endpoint backward compatible. Test mixed precedence, chained operators, repeated equals, and division by zero in the middle of an expression. Update the README's design decisions.

### 3. Decimal noise

> Remove binary floating-point noise from API results, so that 0.1 + 0.2 returns 0.3. Choose the simplest approach that doesn't damage very large or very small values, and explain the trade-off in the README. Add tests for decimal noise, very large and very small numbers, and repeating decimals such as 1 / 3.
