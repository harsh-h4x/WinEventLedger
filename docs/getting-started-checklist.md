# Getting started checklist

WinEventLedger is an offline, privacy-conscious Windows Event Viewer XML export summarizer, available as a Go library and CLI. Use this checklist for a first run.

## Before you start

- Export events from Windows Event Viewer as XML and keep the file local. Review it before sharing, because event data can contain host names, account names, and paths.
- Install the Go version stated in the README if you are building from source.
- Start with a small export so the summary is easy to check by hand.

## First run

1. Follow the README to build or install the CLI.
2. Run it against the small XML export and save the output to a file.
3. Compare a few totals and event IDs with Event Viewer before trusting the summary on a large export.

## If something fails

- If parsing fails, confirm the input is an XML export and not a binary .evtx file.
- If the summary is empty, check that the export contains events in the time range you selected.
- If output looks incomplete, rerun with the smallest export that still shows the problem.

## Reporting an issue

Include your operating system, Go version, the exact command, and a redacted XML sample that reproduces the result. Do not attach an unredacted production export.
