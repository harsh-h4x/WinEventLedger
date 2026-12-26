# WinEventLedger: captured synthetic workflow

Summarize a fictional exported XML document: three events, UTC time bounds, event ID counts and provider aliases.

![WinEventLedger actual captured command output and exit statuses, rendered for readability](../assets/synthetic-workflow.png)

![Silent WinEventLedger replay showing real command invocation and captured output](../assets/synthetic-workflow.gif)

[Read the exact captured transcript](synthetic-workflow.txt). The image and GIF are terminal-style renders of actual command output; the GIF is a paced silent replay, not a native GUI or realtime screen recording.

## Reproduce

Linux x86_64. Source commit: `9364bb881fdd86624d4d2595229b2bd979882db0`. Go 1.27.5; built from the source commit above with `go build -trimpath`.

Build with `go build -trimpath ./cmd/wineventledger`. The recording used a dedicated scratch directory with the binary at `../bin/wineventledger`. Adapt the executable path to your own installation. Run these commands from the project root:

```sh
../bin/wineventledger -version
../bin/wineventledger examples/synthetic-export.xml
```

The captured commands ran with the bundled synthetic examples and returned exit codes 0, 0. Binary SHA-256: `080d748248adcfbd30e8a04419e06cc4161d43b20af532cc2c036cf17537d10f`.

## Interpretation and limits

Executed the Go CLI on Linux x86_64, reading only a bundled invented XML file. This is not live Windows collection, EVTX parsing, native Windows runtime verification, or an anonymity guarantee.

These examples are a local smoke run, not production validation or coverage guarantees.
