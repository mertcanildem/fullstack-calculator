# Coverage

Generated with the commands in the [README](../README.md#tests-and-coverage).

## Backend

All tests pass. `main` itself is not covered; the functions it calls are.

```
ok    calculator/cmd/server  0.010s  coverage: 75.0% of statements
ok    calculator/internal/api  0.009s  coverage: 96.9% of statements
ok    calculator/internal/calculator  coverage: 100.0% of statements
calculator/cmd/server/main.go:21:  main  0.0%
calculator/cmd/server/main.go:32:  run  100.0%
calculator/cmd/server/main.go:42:  newServer  100.0%
calculator/cmd/server/main.go:53:  serve  100.0%
calculator/internal/api/api.go:44:  NewHandler  100.0%
calculator/internal/api/api.go:58:  handleHealth  100.0%
calculator/internal/api/api.go:62:  handleCalculate  100.0%
calculator/internal/api/api.go:72:  handleEvaluate  100.0%
calculator/internal/api/api.go:84:  readRequest  100.0%
calculator/internal/api/api.go:103:  respond  100.0%
calculator/internal/api/api.go:123:  decodeJSON  87.5%
calculator/internal/api/api.go:140:  classify  100.0%
calculator/internal/api/api.go:159:  writeError  100.0%
calculator/internal/api/api.go:163:  writeJSON  75.0%
calculator/internal/calculator/calculator.go:51:  Calculate  100.0%
calculator/internal/calculator/calculator.go:70:  Evaluate  100.0%
calculator/internal/calculator/calculator.go:114:  runsBefore  100.0%
calculator/internal/calculator/calculator.go:120:  finish  100.0%
calculator/internal/calculator/calculator.go:130:  toRats  100.0%
calculator/internal/calculator/calculator.go:139:  fromFloat  100.0%
calculator/internal/calculator/calculator.go:150:  exact  100.0%
calculator/internal/calculator/calculator.go:156:  divide  100.0%
calculator/internal/calculator/calculator.go:163:  percentage  100.0%
calculator/internal/calculator/calculator.go:168:  power  100.0%
calculator/internal/calculator/calculator.go:181:  exactPower  100.0%
calculator/internal/calculator/calculator.go:197:  sqrt  100.0%
total:  (statements)  95.7%
```

## Frontend

60 tests pass. Files with full coverage are left out of the table.

```
-------------------|---------|----------|---------|---------|-------------------
File               | % Stmts | % Branch | % Funcs | % Lines | Uncovered Line #s
-------------------|---------|----------|---------|---------|-------------------
All files          |     100 |    98.05 |     100 |     100 |
 useCalculator.ts  |     100 |    66.66 |     100 |     100 | 15-18
-------------------|---------|----------|---------|---------|-------------------

=============================== Coverage summary ===============================
Statements   : 100% ( 137/137 )
Branches     : 98.05% ( 101/103 )
Functions    : 100% ( 35/35 )
Lines        : 100% ( 110/110 )
================================================================================
```
