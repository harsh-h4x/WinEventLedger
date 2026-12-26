# Safe sharing checklist

WinEventLedger works offline, but a generated report can still contain details from the source export. Use this checklist before you attach a report to a ticket, chat or public issue.

## Before sharing

- Confirm that the recipient needs the report and is allowed to see event data from that machine.
- Review host names, user names, domain names, IP addresses and file paths.
- Remove or replace account identifiers that are not needed for the investigation.
- Check service names, scheduled task names and application paths for internal project names.
- Read the timeline for working hours, travel, software use or other personal patterns.
- Search the file for words such as password, token, secret and key, then inspect any matches in context.

## Choose the smallest useful extract

Share counts and event IDs first when they answer the question. Add full messages only for the events under discussion. If you redact a value, replace it consistently so that repeated references to the same host or account remain understandable.

## Keep the original private

Store the original XML export and the unredacted report in the same protected location. Record who received the shared copy, when it was sent and when it should be deleted. For a public bug report, create a small synthetic export that reproduces the parsing problem without using real event data.
