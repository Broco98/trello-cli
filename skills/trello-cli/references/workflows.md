# trello-cli workflows

Worked, multi-step recipes. They all lean on two ideas from the main skill: use
`--json` for anything you parse, and branch on exit codes (`0` ok, `2` usage,
`3` auth, `4` not found, `5` ambiguous). The binary is `trello` (alias `tl`).

## Resolve a card by fuzzy name, then act on its id

Acting by id is robust (no re-resolution, no ambiguity). Resolve once, reuse the id.

```bash
board="Roadmap"
# Try to get the id; capture the exit code to handle ambiguity.
if id=$(trello card view "login bug" --board "$board" --json --jq '.id' 2>/dev/null | tr -d '"') && [ -n "$id" ]; then
  trello card comment "$id" --message "looking into this"
  trello card move "$id" --list "In Progress"
else
  # Ambiguous or not found — show candidates and stop.
  trello card list --board "$board" --json --fields id,name | jq -r '.[] | "\(.id)\t\(.name)"'
fi
```

Why: a name like "login bug" may match several cards (exit 5) or none (exit 4).
Resolving to a single id up front means every later command is unambiguous.

## Triage an inbox list: move everything to "Triaged"

```bash
board="Roadmap"
trello card list --board "$board" --list "Inbox" --json --fields id,name \
| jq -r '.[].id' \
| while read -r id; do
    trello card move "$id" --list "Triaged"
  done
```

Why: list with `--fields id` to get a clean id stream, then loop. Each `move`
takes an id, so there is no name ambiguity inside the loop.

## Bulk-create cards from a text file

One card per line of `tasks.txt`, all into "To Do":

```bash
while IFS= read -r title; do
  [ -z "$title" ] && continue
  trello card create --list "To Do" --name "$title" \
    || echo "failed: $title (exit $?)" >&2
done < tasks.txt
```

Why: `create` confirmation is on stderr and the data (if `--json`) on stdout, so
this stays quiet on success and only reports failures, with the exit code.

## Find overdue cards on a board

```bash
trello card list --board "Roadmap" --json \
  --jq '.[] | select(.due != null and .due < "2026-06-28") | {id, name, due}'
```

Why: the built-in `--jq` runs without a `jq` binary installed, so this works in a
minimal environment. (Comparison is lexicographic on ISO-8601 strings, which is
correct for dates.)

## Snapshot a board to JSON (lists + their cards)

```bash
board="Roadmap"
trello list list --board "$board" --json --fields id,name \
| jq -r '.[].id' \
| while read -r lid; do
    echo "## list $lid"
    trello card list --list "$lid" --json --fields id,name,due
  done
```

Why: lists first, then cards per list. Using ids from the first call avoids
re-resolving names.

## First-run setup for an agent session

```bash
# 1. Credentials (env is simplest for agents/CI).
export TRELLO_API_KEY=...
export TRELLO_TOKEN=...

# 2. Confirm auth and see the account.
trello auth status || { echo "auth failed (exit $?)"; exit 1; }

# 3. Pin a default board so later commands can omit --board.
trello board set-default "Roadmap"
```

Why: setting a default board removes a repeated argument from every later command
and keeps invocations short and predictable.

## Handling ambiguity programmatically

When a name matches several objects, the command exits 5 and prints candidate
`id  name` lines to stderr. Capture them to choose:

```bash
if ! trello card view "report" --board "Roadmap" --json >/tmp/out 2>/tmp/err; then
  if [ $? -eq 5 ]; then
    echo "Multiple matches; pick an id:" >&2
    cat /tmp/err >&2     # candidate id/name lines are here
  fi
fi
```

Why: candidates go to stderr (stdout stays data-only), so you read them from the
error stream and then re-run with the chosen id.
