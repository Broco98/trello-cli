# trello-cli

An AI-agent-first CLI for Trello, modeled on `gh`. It speaks JSON cleanly, keeps
data on stdout and messaging on stderr, and uses predictable exit codes so it is
easy to script and to drive from agents.

## Install

```bash
go install github.com/Broco98/trello-cli/cmd/trello@latest
```

This installs a `trello` binary into your `$GOBIN` (or `$GOPATH/bin`). Make sure
that directory is on your `PATH`.

## Authentication

You need a Trello **API key** and **token** (create them at
<https://trello.com/app-key>).

### `auth login`

The API key is passed with `--api-key`. The token is read from **stdin** (so it
never lands in your shell history) or from a file via `--token-file`:

```bash
# token piped on stdin
printf '%s' "$MY_TRELLO_TOKEN" | trello auth login --api-key "$MY_TRELLO_API_KEY"

# or from a file
trello auth login --api-key "$MY_TRELLO_API_KEY" --token-file ./token.txt
```

Credentials are stored in your OS keychain. If the keychain is unavailable,
`trello` falls back to a **plaintext** file at
`$XDG_CONFIG_HOME/trello-cli/credentials` (mode `0600`) and prints a warning to
stderr — prefer environment variables or a working keychain in that case.

- `trello auth status` — show the active account and which credential source is in use.
- `trello auth logout` — remove stored credentials.

### Credential precedence

For every value (key and token independently), resolution is:

```
command flag  >  environment variable  >  stored (keychain / fallback file)
```

The environment variables are `TRELLO_API_KEY` and `TRELLO_TOKEN`:

```bash
export TRELLO_API_KEY=...
export TRELLO_TOKEN=...
trello board list
```

If no key/token can be resolved, the command exits with code **3** (auth error).

## Command reference

| Command | Verb | Description |
| --- | --- | --- |
| `auth` | `login` | Store credentials (`--api-key`; token from stdin or `--token-file`) |
| | `logout` | Remove stored credentials |
| | `status` | Show active account and credential source |
| `board` | `list` | List your boards |
| | `view <board>` | View a board by id or name |
| | `set-default <board>` | Set the default board used when `--board` is omitted |
| `list` | `list` | List the lists in a board (`--board`) |
| `card` | `list` | List cards in a board or list (`--board`, `--list`) |
| | `view <card>` | View a card by id, or by name within a board (`--board`) |
| | `create` | Create a card (`--board`, `--list`, `--name`, `--desc`, `--due`, `--label`) |
| | `edit <card>` | Edit a card's fields (`--name`, `--desc`, `--due`, `--list`, `--board`) |
| | `move <card>` | Move a card to another list (`--list`, `--board`) |
| | `comment <card>` | Add a comment (`--message`, `--board`) |
| | `label <card>` | Add or remove a label (`--add`, `--remove`, `--board`) |
| | `close <card>` | Archive (close) a card (`--board`) |

Boards, lists, and cards can be referenced by **id** or by **name**. Names are
resolved against the relevant board; an ambiguous name (more than one match)
exits with code **5**, and a name that matches nothing exits with code **4**.

The default board (set via `board set-default`) is used whenever `--board` is not
given. Configuration is stored at `$XDG_CONFIG_HOME/trello-cli/config.yml`.

## Output model

By default commands render compact, human-readable **tables**. When stdout is a
TTY, JSON output is pretty-printed; when piped, it is compact — so scripts and
agents get stable machine output for free.

| Flag | Effect |
| --- | --- |
| `--json` | Emit JSON instead of a table (all fields unless `--fields` is given) |
| `--fields a,b,c` | With `--json`, project only the named fields |
| `--jq <expr>` | Filter the JSON output with a built-in jq expression |
| `--no-color` | Disable color output |

```bash
trello board list --json
trello card list --board "Roadmap" --json --fields id,name,due
trello card list --board "Roadmap" --json --jq '.[] | select(.due != null) | .name'
```

Color is also suppressed automatically when `NO_COLOR` is set, when
`TERM=dumb`, or when stdout is not a terminal.

## Stream contract

- **stdout** carries **data only** — table rows or JSON. Nothing else is written there.
- **stderr** carries all **messaging** — confirmations (e.g. "Saved Trello
  credentials.", create/move confirmations), warnings, and errors.

This means you can always pipe stdout into `jq`, another tool, or a file without
having to strip prose, and `2>/dev/null` will hide chatter without losing data.

## Exit codes

| Code | Name | Meaning |
| --- | --- | --- |
| 0 | OK | Success |
| 1 | Error | Generic / runtime error |
| 2 | Usage | Bad invocation (unknown flag, missing/extra arguments) |
| 3 | Auth | Missing or invalid credentials |
| 4 | Not found | Referenced board/list/card did not match anything |
| 5 | Ambiguous | A name matched more than one object |

With `--json`, errors are emitted as a structured envelope on stderr:

```json
{"error":{"code":4,"message":"no board matches \"roadmap\""}}
```

## Development

```bash
go build -o trello ./cmd/trello   # build the binary
go test ./...                     # run the full test suite
go vet ./...                      # static checks
```
