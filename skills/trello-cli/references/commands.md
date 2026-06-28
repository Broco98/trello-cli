# trello-cli command reference

Full command and flag reference. The binary is `trello` (alias `tl`). Global
flags work on every command:

| Global flag | Effect |
| --- | --- |
| `--json` | emit JSON instead of a table |
| `--fields a,b,c` | with `--json`, project only these fields |
| `--jq <expr>` | filter JSON output with a built-in jq engine (no `jq` binary needed) |
| `--no-color` | disable color (also off when `NO_COLOR`/`TERM=dumb`/not a TTY) |
| `--help` | help for any command; `--version` on the root |

Exit codes: `0` ok, `1` error, `2` usage, `3` auth, `4` not found, `5` ambiguous.

## auth

### `trello auth login`
Store credentials. The API key is a flag; the token is read from stdin (or
`--token-file`) so it never lands in shell history. Stored in the OS keychain,
falling back to a chmod-600 plaintext file (with a stderr warning) if the keychain
is unavailable.

| Flag | Required | Description |
| --- | --- | --- |
| `--api-key` | yes | Trello API key |
| `--token-file` | no | read the token from this file instead of stdin |

```bash
printf '%s' "$TOKEN" | trello auth login --api-key "$KEY"
trello auth login --api-key "$KEY" --token-file ./token.txt
```

### `trello auth status`
Print the active account (username) and which credential source won (flag / env /
keychain). Never prints the token. Exits 3 if nothing resolves.

### `trello auth logout`
Remove stored credentials (keychain and any fallback file).

## board

### `trello board list`
List your boards. Table columns: ID, NAME.
```bash
trello board list
trello board list --json --fields id,name
```

### `trello board view <board>`
Show one board, referenced by id or name. By id it fetches directly; by name it
matches among your boards (exit 5 if ambiguous, 4 if none).

### `trello board set-default <board>`
Resolve the board and save its id to `$XDG_CONFIG_HOME/trello-cli/config.yml`.
Afterward any command that takes `--board` will use it when the flag is omitted.
Confirmation goes to stderr.

## list

### `trello list list`
List the lists (columns) of a board.

| Flag | Required | Description |
| --- | --- | --- |
| `--board` | no* | board id or name (*required unless a default board is set) |

```bash
trello list list                       # default board
trello list list --board "Roadmap"
trello list list --board "Roadmap" --json --fields id,name
```

## card

Card commands accept a card by id or by name. Resolving a card by **name** needs
a board context (`--board` or a default board); by **id** it does not. A bare
positional `<card>` is the card reference.

### `trello card list`
Cards in a board, or in one list when `--list` is given.

| Flag | Description |
| --- | --- |
| `--board` | board id or name (or default) |
| `--list` | list id or name; filters to that one list |

```bash
trello card list --board "Roadmap"
trello card list --list "To Do"
trello card list --list "To Do" --json --fields id,name,due,idList
```

### `trello card view <card>`
Show one card. By id: direct. By name: searched within `--board`/default board.
Card JSON fields: `id`, `name`, `desc`, `due`, `idList`, `labels` (each label has
`id`, `name`, `color`).

### `trello card create`
Create a card. `--list` and `--name` are required.

| Flag | Required | Description |
| --- | --- | --- |
| `--list` | yes | destination list id or name |
| `--name` | yes | card title |
| `--board` | no | board context for resolving `--list`/labels by name |
| `--desc` | no | description |
| `--due` | no | due date (ISO 8601, e.g. `2026-07-01`) |
| `--label` | no | label name or id; repeatable (`--label bug --label urgent`) |

Returns the created card. Non-JSON prints `created card <name> (<id>)` to stderr;
with `--json` the card object goes to stdout.
```bash
trello card create --list "To Do" --name "Fix login" --due 2026-07-01 --label bug
id=$(trello card create --list "To Do" --name "Fix login" --json --jq '.id' | tr -d '"')
```

### `trello card edit <card>`
Change any subset of fields. Only the flags you pass are modified (others are
left untouched). Passing `--list` moves the card.

| Flag | Description |
| --- | --- |
| `--name` / `--desc` / `--due` | new values |
| `--list` | move to this list |
| `--board` | board context when the card is given by name |

### `trello card move <card>`
Move a card to another list. `--list` is required.
```bash
trello card move "Fix login" --list "In Progress"
```

### `trello card comment <card>`
Add a comment. `--message` is required. Confirmation (`added comment <id>`) on
stderr.

### `trello card label <card>`
Add or remove one label. Exactly one of `--add` / `--remove` is required (both or
neither → exit 2). The label is a name or id, resolved against the card's board.
```bash
trello card label "Fix login" --add urgent
trello card label "Fix login" --remove bug
```

### `trello card close <card>`
Archive (close) the card. Confirmation on stderr.

## Configuration & files

- Config: `$XDG_CONFIG_HOME/trello-cli/config.yml` (or `~/.config/...`). Holds the
  default board id.
- Fallback credentials (only if keychain unavailable): a sibling `credentials`
  file, mode 0600.
- API base URL can be overridden with `TRELLO_API_BASE_URL` (used for testing
  against a mock server).
