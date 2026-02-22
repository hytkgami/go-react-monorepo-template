---
paths:
  - 'backend/**/*_test.go'
---

# Test Guideline

- All test functions should call `t.Parallel()` at the beginning of the function to enable parallel execution of tests, unless there is a specific reason not to (e.g., tests that modify global state or rely on environment variables).
- All test functions are in `${package}_test` package to avoid accessing unexported fields or methods directly.
- If you want to use private fields or methods in your tests, you can define them in export_test.go file in the same package and use them in your test files.
