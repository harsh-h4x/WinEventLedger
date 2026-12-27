# Frequently asked questions

## What is WinEventLedger?

WinEventLedger is a Go based Windows Event Log ledger and forensic timeline tool. It reads Windows event channels, stores a tamper evident local record, and exports timelines for investigation.

## Which Windows versions and event channels are supported?

Check the README for the current support matrix. The project focuses on Windows Event Log channels such as System, Security, Application, Setup, PowerShell Operational, and Task Scheduler Operational.

## Do I need administrator rights?

Some channels, especially Security, may require elevated rights or membership in a group with event log read access. If a channel returns no events or access denied, retry from an elevated terminal and check local policy.

## How do I run WinEventLedger locally?

Install Go, clone the repository, and follow the build and run commands in the README. Example configurations are in the `examples` directory.

## What does tamper evident mean here?

The ledger records events in a way that makes later edits detectable, for example through hashing and chaining. It does not make a compromised machine trustworthy, and it does not replace endpoint protection or central log collection.

## Can I export a timeline?

Yes. WinEventLedger is designed to export forensic timelines. Check the README and examples for the current export formats and command options.

## Why are events missing?

Check that the channel exists, auditing is enabled for the events you expect, the time range includes the events, and the account running the tool can read the channel. Also check whether the event log wrapped or was cleared before collection.

## How do I run the tests?

Install Go and run `go test ./...` from the repository root. Some Windows specific tests may need to run on Windows.

## Where should I report a bug?

Open a GitHub issue with your Windows version, Go version, command, channel names, error output, and steps to reproduce the problem. Remove sensitive hostnames, usernames, IP addresses, and event data before posting logs.

## Where should I report a security issue?

Follow the process in `SECURITY.md` instead of posting exploit details in a public issue.
