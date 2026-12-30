# Coverage

Generated with the commands in the [README](../README.md#tests-and-coverage).

## Backend

`cmd/server` only starts and stops the server and has no unit tests, which lowers the total.

```
calculator/cmd/server/main.go:20:  main  0.0%
calculator/cmd/server/main.go:27:  run  0.0%
calculator/internal/api/api.go:37:  NewHandler  100.0%
calculator/internal/api/api.go:50:  handleHealth  100.0%
calculator/internal/api/api.go:54:  handleCalculate  100.0%
calculator/internal/api/api.go:92:  decodeJSON  87.5%
calculator/internal/api/api.go:109:  classify  100.0%
calculator/internal/api/api.go:128:  writeError  100.0%
calculator/internal/api/api.go:132:  writeJSON  75.0%
calculator/internal/calculator/calculator.go:38:  Calculate  100.0%
calculator/internal/calculator/calculator.go:61:  divide  100.0%
calculator/internal/calculator/calculator.go:68:  power  100.0%
calculator/internal/calculator/calculator.go:75:  sqrt  100.0%
total:  (statements)  81.1%
```

## Frontend

54 tests pass. Files with full coverage are left out of the table.

```
-------------------|---------|----------|---------|---------|-------------------
File               | % Stmts | % Branch | % Funcs | % Lines | Uncovered Line #s
-------------------|---------|----------|---------|---------|-------------------
All files          |     100 |    98.01 |     100 |     100 |
 useCalculator.ts  |     100 |    66.66 |     100 |     100 | 15-18
-------------------|---------|----------|---------|---------|-------------------

=============================== Coverage summary ===============================
Statements   : 100% ( 121/121 )
Branches     : 98.01% ( 99/101 )
Functions    : 100% ( 30/30 )
Lines        : 100% ( 97/97 )
================================================================================
```
