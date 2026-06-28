---
name: trello-cli
description: Drive Trello from the shell with the `trello` CLI (short alias `tl`) — read and manage boards, lists, and cards. Use this skill whenever the user wants to view, create, move, edit, comment on, label, or archive Trello cards, inspect boards or lists, or wire Trello into a script — even when they don't name the tool and just say things like "add a task to my board", "what's in my To Do column", "move this card to Done", "comment on the login bug card", or "triage my Trello inbox". Covers JSON output for parsing, exit-code branching, and resolving boards/lists/cards by name or id.
---

# trello-cli

`trello` is an AI-agent-first Trello CLI modeled on `gh`. It is built to be driven
by you: it emits clean JSON, separates data from messages, and uses stable exit
codes so you can branch on outcomes instead of scraping prose.

The command is `trello` (or the short alias `tl` — they are identical). Examples
below use `trello`; substitute `tl` freely.

## Mental model

Everything is `trello <noun> <verb> [flags]`. The nouns mirror Trello's object
model: `board` ▸ `list` ▸ `card`, plus `auth`. Every noun uses the same verb
vocabulary (`list`, `view`, `create`, `edit`, `move`, …), so once you know one
noun you can predict the others.

Two habits make automation reliable:

1. **Add `--json` and read stdout.** Default output is a human table; that is for
   people. When you are going to parse the result, always pass `--json` so you get
   structured data. Never scrape the table.
2. **Branch on the exit code, not on the message text.** Error messages may change;
   exit codes are a contract (see below). Read them with `$?`.

## First: is the user authenticated?

Commands that hit Trello need an API key + token. If a command exits with code
**3**, credentials are missing or invalid. Resolution order (per value): command
flag → environment variables `TRELLO_API_KEY` / `TRELLO_TOKEN` → stored login
(OS keychain). For agents and CI, the env vars are the simplest path:

```bash
export TRELLO_API_KEY=...   # from https://trello.com/app-key
export TRELLO_TOKEN=...
```

`trello auth status` reports the active account and which source won. Never pass a
token as a flag value — it leaks into `ps`/shell history; `auth login` reads it
from stdin.

## Command grammar

| Noun | Verb | What it does |
| --- | --- | --- |
| `auth` | `login` / `logout` / `status` | manage credentials |
| `board` | `list` | list your boards |
| | `view <board>` | show one board (by id or name) |
| | `set-default <board>` | remember a board so `--board` becomes optional |
| `list` | `list` | list the lists (columns) in a board (`--board`) |
| `card` | `list` | cards in a board or one list (`--board`, `--list`) |
| | `view <card>` | show one card |
| | `create` | new card (`--list`, `--name` required; `--desc`, `--due`, `--label`) |
| | `edit <card>` | change fields (`--name`, `--desc`, `--due`, `--list`) |
| | `move <card>` | move to another list (`--list`) |
| | `comment <card>` | add a comment (`--message`) |
| | `label <card>` | add/remove a label (`--add` xor `--remove`) |
| | `close <card>` | archive the card |

`trello list list` is not a typo: the noun is `list` (a Trello column) and the
verb is also `list`. Full flag details are in `references/commands.md`.

## Output: getting parseable data

| Flag | Effect |
| --- | --- |
| `--json` | emit JSON instead of a table (all fields unless `--fields` given) |
| `--fields a,b,c` | with `--json`, keep only these fields |
| `--jq <expr>` | filter the JSON with a built-in jq engine (no `jq` binary needed) |

Built-in `--jq` emits **JSON-encoded** values, so a scalar like `.id` comes out
quoted (`"abc"`). To capture a raw scalar, strip the quotes:

```bash
id=$(trello card create --list "To Do" --name "Ship v1" --json --jq '.id' | tr -d '"')
```

JSON is pretty-printed on a terminal and compact when piped — you always get
stable machine output in a pipe without doing anything.

## Exit codes — branch on these

| Code | Meaning | What you should do |
| --- | --- | --- |
| 0 | success | continue |
| 1 | generic error | inspect stderr |
| 2 | usage error (bad flag/arg) | fix the invocation |
| 3 | auth error | set `TRELLO_API_KEY`/`TRELLO_TOKEN` or run `auth login` |
| 4 | not found | the board/list/card name/id matched nothing |
| 5 | ambiguous name | more than one match — re-run with the **id** instead |

```bash
if trello card view "Some Task" --board "Roadmap" --json >/tmp/c.json 2>/dev/null; then
  name=$(trello card view "$(jq -r .id /tmp/c.json)" --json --jq '.name' | tr -d '"')
else
  case $? in
    4) echo "no such card" ;;
    5) echo "ambiguous — listing candidates"; trello card list --board "Roadmap" --json --fields id,name ;;
    3) echo "not authenticated" ;;
  esac
fi
```

## Referencing boards, lists, and cards

You can use a **name** or a 24-char hex **id**. Names are matched
case-insensitively against the relevant board. Prefer ids when you have them —
they skip resolution and never go ambiguous.

- A name that matches nothing → exit **4**.
- A name that matches several objects → exit **5**, and the candidate `id  name`
  lines are printed to **stderr**. Read them, pick the id, and retry.

Resolving a card by **name** needs a board context (`--board`, or a default set
via `board set-default`); resolving by **id** does not.

## Stream contract

stdout is **data only** (table or JSON). stderr carries everything else —
confirmations ("created card …"), warnings, errors, and ambiguity candidates. So
`cmd --json | jq …` is always safe, and `2>/dev/null` hides chatter without
dropping data. After a mutation (`create`/`move`/`comment`/`close`), the
human-readable confirmation is on stderr; use `--json` if you need the object.

## Common workflows

Read `references/workflows.md` for worked recipes (triage an inbox list, move a
card across columns, bulk-create from a list, find a card by fuzzy name and act on
its id). Reach for it whenever the task is more than a single command — it will
save you from rediscovering the id-resolution and exit-code patterns each time.

A few one-liners to start:

```bash
trello board list                                   # what boards exist
trello list list --board "Roadmap"                  # columns in a board
trello card list --list "To Do" --json --fields id,name,due
trello card create --list "To Do" --name "Fix login bug" --due 2026-07-01 --label bug
trello card move "Fix login bug" --list "In Progress"
trello card comment "Fix login bug" --message "picked up"
```

## Reference files

- `references/commands.md` — every command, all flags, and what each returns.
- `references/workflows.md` — multi-step recipes that compose the commands above.
