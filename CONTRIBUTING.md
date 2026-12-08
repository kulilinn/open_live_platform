# Contributing

Thank you for helping improve Open Live Platform.

1. Create a focused branch from the latest `main`.
2. Keep changes small and explain the behavior they add or change.
3. Run `gofmt -w cmd internal` and `go test ./...`.
4. Use synthetic fixtures and placeholder domains in tests and documentation.
5. Open a pull request with a short summary and verification notes.

Do not commit credentials, private customer information, internal URLs, or data exports. If a change needs a service integration, add a narrow interface and a local fake instead of embedding a provider account.

