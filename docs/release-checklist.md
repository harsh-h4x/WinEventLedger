# Release checklist

Use this checklist before publishing a WinEventLedger release.

## Before tagging

- [ ] Confirm the release tag matches the intended version.
- [ ] Run `go test ./...` and fix any failures.
- [ ] Run `go vet ./...` and review the output.
- [ ] Build the CLI from `cmd` and smoke test it with sample Event Viewer XML.
- [ ] Run at least one file from `examples` and check the ledger output.
- [ ] Review `scripts` and release assets for stale paths or version strings.

## After publishing

- [ ] Download the published CLI and repeat the sample XML smoke test.
- [ ] Confirm installation instructions in `README.md` match the release assets.
- [ ] Publish release notes covering parsing changes and known limitations.
