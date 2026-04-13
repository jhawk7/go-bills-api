---
name: bill-automation
description: Automates the lifecycle of bill processing from Gmail to InfluxDB on the 1st of every month. It finds unread messages with the "Bills" label, extracts data, saves to bills.json, posts to the go-bills-api, and marks messages as read.
---

# Bill Automation

This skill automates the extraction and ingestion of billing data.

## Workflow

1. **Fetch**: Use `gmail.search` with `label:Bills is:unread` to find new bills.
2. **Extract**: For each message:
    - Use `gmail.get` to retrieve the content.
    - Extract the bill type (from sender or subject).
    - Extract the amount: for credit cards, use the "Statement Balance"; for other bills, use the total amount due (regex for `$XX.XX`).
    - Extract the due date.
3. **Save**: Consolidate the data into a `bills.json` file in the workspace.
4. **Ingest**: Use `run_shell_command` to POST the `bills.json` content to the URL defined in your `.env` (e.g., `BILLS_API_URL`).
5. **Finalize**: Use `gmail.modify` to remove the `UNREAD` label from the processed messages.

## Environment Variables

The skill relies on the following variables (typically found in your `.env` file):
- `BILLS_API_URL`: The endpoint where the JSON payload should be sent (e.g., `http://localhost:8080/bills`).

## Scheduling

To run this on a schedule (1st of every month at 9 AM), you can use a cron job:

```bash
0 9 1 * * gemini "process my unread bills with the bill-automation skill"
```
