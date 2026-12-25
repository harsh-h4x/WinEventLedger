# Contributing

Use synthetic XML only. Never create an issue containing an actual Windows log export, event payload, credential, computer name, or private provider identifier.

Include the version, OS and Go version, minimal synthetic reproducer, expected result, and actual result. Keep proposed features local, aggregate-only, and privacy-conscious.

Before proposing a pull request:

- Run gofmt on modified Go files.
- Run go test ./... and go vet ./...
- Include a regression test for parser or output changes.
- Preserve stable summaries and fail-closed errors.

Documentation improvements and synthetic fixtures are welcome. Do not add live collection, remote log access, or privileged system inspection.
