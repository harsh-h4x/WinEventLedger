<p align="center"><img src="assets/wineventledger.svg" alt="WinEventLedger: offline Windows Event XML summary" width="780"></p>

# WinEventLedger

[![CI](https://github.com/harsh-h4x/WinEventLedger/actions/workflows/ci.yml/badge.svg)](https://github.com/harsh-h4x/WinEventLedger/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/harsh-h4x/WinEventLedger)](https://github.com/harsh-h4x/WinEventLedger/releases)
[![MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A Go library and CLI for summarizing a supplied Windows Event Viewer XML export. Counts EventIDs and provider groups and reports the first and last event times in UTC. Reads ordinary local files; does not extract event payloads, collect live events or require elevated privileges.

[Release downloads](https://github.com/harsh-h4x/WinEventLedger/releases) · [Go module documentation](https://pkg.go.dev/github.com/harsh-h4x/WinEventLedger)

## Install and try the synthetic demo

```sh
go install github.com/harsh-h4x/WinEventLedger/cmd/wineventledger@v0.1.0
wineventledger examples/synthetic-export.xml
wineventledger -format json examples/synthetic-export.xml
```

The example is deliberately fictional. Download it from this repository or find it inside the release archive.

![Terminal-style rendering of captured CLI output from the synthetic fixture](assets/demo.png)

The real captured output is also saved as [plain text](docs/demo-output.txt).

## Captured synthetic workflow

![WinEventLedger captured command output rendered as a silent terminal replay](assets/synthetic-workflow.gif)

[Static screenshot, exact commands, captured transcript and limitations](docs/synthetic-workflow.md). The animation replays captured CLI output from a local Linux x86_64 run using bundled fictional inputs; it is not a native GUI recording.

## What's in the report?

- Number of supplied event records.
- Earliest and latest `SystemTime` in UTC, or no range for an empty export.
- Decimal EventID counts in ascending event ID order.
- Provider group counts, including per-provider event ID counts.
- Exact, fixed allowlist names for selected common Windows providers; unrecognized name/source/GUID values receive export-local aliases such as `redacted-provider-001`. Raw custom provider identifiers are never returned.

EventID values are not globally unique across different providers. Legacy event qualifiers are intentionally not combined with the displayed ID. See the [input and output contract](docs/REPORT.md).

The tool ignores event messages, EventData, UserData, computer names, account identifiers, SIDs, process/thread IDs and other System metadata. It does not print original file paths or parser excerpts when rejecting a document. It still reads the supplied file into memory for bounded parsing and its aggregates retain provider identifiers internally until processing completes. This is not a general redaction engine, a parser for arbitrary secret-bearing documents, or a guarantee that a report is anonymous. Provider labels, counts, and exact event times can remain sensitive. Review reports before sharing.

## Supported input

- A well-formed XML document with a Microsoft Event namespace `Event` root, or `Events` wrapper containing direct namespaced Event children. One XML document only.
- Each event must have exactly one direct `System` with one usable `Provider`, one decimal `EventID` (0–65535), and one `TimeCreated SystemTime` in RFC3339 format with timezone.
- UTF-8 (optional BOM) and UTF-16 LE/BE (BOM required), with matching encoding declarations if present.
- Maximum 8 MiB raw input, 10,000 event records, 512 provider groups, 64 nesting levels, 500,000 XML tokens, and 128 attributes per element.

XML directives/DTDs, non-declaration processing instructions, malformed documents, unsupported roots, mismatched namespaces, incomplete records, and limit violations are rejected without emitting a partial report. No external XML entity or resource resolution is configured. The parser validates a narrow metadata subset; it does not perform full Windows XSD validation. It deliberately does not parse EVTX, ETL or binary logs.

CLI exit status: `0` successful summary; `2` invalid arguments, unreadable/unsupported input, structural error, or output failure.

Use files you have authorization to handle. The CLI rejects symlink inputs and non-regular files; use trusted local directories where another process cannot replace a file concurrently.

## Go library

```go
package main

import (
    "fmt"
    "os"

    "github.com/harsh-h4x/WinEventLedger"
)

func main() {
    input, err := os.Open("examples/synthetic-export.xml")
    if err != nil { panic(err) }
    defer input.Close()

    report, err := wineventledger.Summarize(input)
    if err != nil { panic(err) }

    fmt.Println(report.Events, len(report.Providers)) // 3 2
}
```

```sh
go get github.com/harsh-h4x/WinEventLedger@v0.1.0
```

Go 1.22+; standard-library-only. The caller owns the reader and is responsible for selecting and closing it. A failed parse returns an error and no usable report. No incident detection, event authenticity verification, host inspection, or event collection is performed.

## Build and verification

```sh
go test -cover ./...
go vet ./...
go build ./cmd/wineventledger
```

Run the optional fuzz smoke test with `go test -fuzz=FuzzSummarize -fuzztime=10s .`. The Linux release builder uses Go, Python 3, GNU tar, gzip, and sha256sum; run `bash scripts/build_release.sh`. Review the release notes for the actual tested OS and architecture. Cross-compiled binaries are not automatically runtime-tested.

Source schema reference: [Microsoft Windows Event Schema](https://learn.microsoft.com/en-us/windows/win32/wes/eventschema-schema) and [SystemPropertiesType](https://learn.microsoft.com/en-us/windows/win32/wes/eventschema-systempropertiestype-complextype).

[Contributing](CONTRIBUTING.md) · [Security and limitations](SECURITY.md)

MIT license. Independent early preview; not affiliated with Microsoft and not an enterprise certification.


## Interpreting event counts

The bundled synthetic example reports 3 events in 2 provider groups. Its event ID counts add up to the same total: Event ID 12 appears twice and Event ID 42 appears once. The provider counts also add up to 3: Microsoft-Windows-Kernel-General accounts for 2 events, and redacted-provider-001 accounts for 1. The indented event ID lines are nested under their provider, so they break down each provider total rather than adding extra events.

Read these counts as a summary of the export you supplied, not as a severity score or a complete inventory of a machine. A larger count can reflect a longer export window, repeated records, or a provider that writes more often. The UTC range and the [report specification](docs/REPORT.md) give the context needed before comparing two summaries.
