# Code

- **CODE1:** `commander.go` holds the `Commander` interface and `New`. `mock_commander.go` is a hand-written mock, not generated, so there is no `make generate`.
- **CODE2:** Tests live beside the code in the same package. `commander_integration_test.go` runs real processes and needs `ps` from procps, which the dev image provides.
- **CODE3:** `.fixtures/` is tracked test data. Leave it in place.
- **CODE4:** Wrap errors with `ctxerrors` and keep sentinels in `errors.go`.
