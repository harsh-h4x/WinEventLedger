# Export privacy checklist

Windows event exports can contain account names, computer names, file paths, and network details. Review an export before sharing it outside your own machine.

## Before sharing

- Prefer a summary or redacted sample over a full raw export.
- Remove user names, host names, IP addresses, and private file paths.
- Check event messages for tokens, passwords, and internal service names.
- Share only the time range and event IDs needed to explain the problem.
- Confirm the recipient still needs the file before sending it.

## When reporting a bug

Include the WinEventLedger version, the command used, and a small redacted XML sample that reproduces the issue. Do not attach a complete production export to a public issue.
