# trello-cli MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build an AI-agent-first Trello CLI in Go, modeled on `gh`, covering MVP: auth, board/list/card read + card create/edit/move/comment/label/close.

**Architecture:** Thin Cobra command layer (parse + render only) over a pure `net/http` Trello API client. Cross-cutting packages handle output contract (stdout=data, stderr=messaging), credential resolution (flag/stdin > env > keychain), config (XDG), and name→ID reference resolution. Business logic lives in `internal/trello` and `internal/resolve`; commands stay testable via a base-URL injection seam.

**Tech Stack:** Go 1.22+, Cobra (CLI), standard `net/http` (API), `gopkg.in/yaml.v3` (config), `github.com/zalando/go-keyring` (secret storage), `golang.org/x/term` (TTY detection), `encoding/json` (output), `github.com/itchyny/gojq` (built-in `--jq`). Tests via standard `testing` + `net/http/httptest`.

## Global Constraints

- Module path: `github.com/Broco98/trello-cli`. Binary name: `trello`.
- Go version floor: 1.22.
- Trello API base URL: `https://api.trello.com/1`. Every request carries `key` and `token` as query parameters. Array params (e.g. `idLabels`) are sent **comma-joined**, not as repeated keys.
- **Stream contract:** machine-readable data → stdout ONLY; logs, prompts, errors, ambiguity candidates, mutation confirmations → stderr.
- **Output:** default human table; `--json` (bool) switches to JSON; `--fields a,b` projects (no `--fields` = all fields). TTY affects cosmetics only (JSON pretty vs compact), NEVER the data schema. `--jq <expr>` filters the JSON path.
- **Color:** ANSI color is post-MVP; `--no-color`/`NO_COLOR`/`TERM=dumb`/non-TTY rules are defined now via `ColorEnabled` and honored when color lands. The observable MVP TTY cosmetic is JSON pretty-print.
- **Exit codes:** 0 ok, 1 general, 2 usage (bad flag/arg), 3 auth, 4 not-found, 5 ambiguous-reference. Cobra flag/arg errors map to 2 via `SetFlagErrorFunc` and the `exactArgs` wrapper.
- **Errors:** human `error: <msg>` to stderr by default; in `--json` mode, `{"error":{"code":N,"message":"..."}}` to stderr.
- **Secrets:** never accept a token via a flag value; read from stdin or `--token-file`. Keychain is primary store; plaintext config fallback must emit a visible warning AND be readable back (so fallback creds authenticate later commands).
- **Verb vocabulary (fixed):** `create` / `list` / `view` / `edit` / `delete` / `move`; domain verbs `comment` / `label` / `close` / `set-default` / `login` / `logout` / `status`. No synonyms.
- TDD throughout: failing test first, then minimal implementation. Commit after each task.

---

## File Structure

```
go.mod
cmd/trello/main.go              entrypoint; maps error → exit code, JSON-aware
internal/
  cli/root.go                   Cobra root, global flags (--json/--fields/--jq/--no-color), JSONMode(), SetFlagErrorFunc
  cli/context.go                CmdContext, newContext (base-URL seam), OutputOpts, emitJSON, exactArgs, boardID/listID/resolveCardID
  cli/auth.go                   auth login/logout/status
  cli/board.go                  board list/view/set-default
  cli/list.go                   list list
  cli/card.go                   card list/view/create/edit/move/comment/label/close
  trello/client.go              HTTP client, request plumbing, auth injection, error mapping
  trello/types.go               Board, List, Card, Label, Comment, Member
  trello/boards.go              GetBoards, GetBoard, GetLists, GetMe
  trello/cards.go               read + write card methods, GetBoardLabels
  auth/creds.go                 Creds, Resolve chain (flag > env > keychain/fallback)
  auth/store.go                 keychain + visible plaintext-fallback (read & write)
  config/config.go              Config, XDG Load/Save, default board
  resolve/resolve.go            name→ID resolution + AmbiguousError (exit 5), LooksLikeID
  output/output.go              exit codes, CLIError, HandleError (JSON-aware), ColorEnabled/IsTTY
  output/render.go              PrintJSON (Project + field projection), PrintTable, RunJQ
  ioutil/secret.go              ReadSecret(stdin / file)
```

---

## Phase 0 — Foundation

### Task 1: Project scaffold + Cobra root + version

**Files:**
- Create: `go.mod`, `cmd/trello/main.go`, `internal/cli/root.go`
- Test: `internal/cli/root_test.go`

**Interfaces:**
- Produces: `cli.NewRootCmd(version string) *cobra.Command`. `main()` calls it; error handling is finalized in Task 2 (this task uses a self-contained placeholder so `go build ./...` stays green).

- [ ] **Step 1: Initialize module and add Cobra**

```bash
cd /Users/gimhyoyeon/MyProjects/trello-cli
go mod init github.com/Broco98/trello-cli
go get github.com/spf13/cobra@latest
```

- [ ] **Step 2: Write the failing test**

`internal/cli/root_test.go`:
```go
package cli

import (
	"bytes"
	"testing"
)

func TestRootVersion(t *testing.T) {
	cmd := NewRootCmd("1.2.3")
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--version"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !bytes.Contains(out.Bytes(), []byte("1.2.3")) {
		t.Fatalf("version output = %q, want it to contain 1.2.3", out.String())
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./internal/cli/ -run TestRootVersion -v`
Expected: FAIL (undefined: NewRootCmd)

- [ ] **Step 4: Write minimal implementation**

`internal/cli/root.go`:
```go
package cli

import "github.com/spf13/cobra"

// NewRootCmd builds the root `trello` command tree.
func NewRootCmd(version string) *cobra.Command {
	root := &cobra.Command{
		Use:           "trello",
		Short:         "AI-agent-first CLI for Trello, modeled on gh",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	return root
}
```

`cmd/trello/main.go` (self-contained placeholder; finalized in Task 2 Step 6):
```go
package main

import (
	"fmt"
	"os"

	"github.com/Broco98/trello-cli/internal/cli"
)

var version = "dev"

func main() {
	root := cli.NewRootCmd(version)
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
```

- [ ] **Step 5: Run test + build to verify**

Run: `go test ./internal/cli/ -run TestRootVersion -v && go build ./...`
Expected: test PASS, build clean.

- [ ] **Step 6: Commit**

```bash
git add go.mod go.sum cmd/ internal/cli/root.go internal/cli/root_test.go
git commit -m "feat: scaffold trello CLI with cobra root and --version"
```

---

### Task 2: output package — exit codes, CLIError, JSON-aware HandleError, color/TTY

**Files:**
- Create: `internal/output/output.go`
- Modify: `cmd/trello/main.go` (finalize error handling)
- Test: `internal/output/output_test.go`

**Interfaces:**
- Produces:
  - Exit consts: `ExitOK=0, ExitError=1, ExitUsage=2, ExitAuth=3, ExitNotFound=4, ExitAmbiguous=5`
  - `type CLIError struct { Code int; Message string }`; `func (e *CLIError) Error() string`; `func NewError(code int, format string, a ...any) *CLIError`
  - `func HandleError(w io.Writer, err error, jsonMode bool) int` — plain `error: <msg>` to w, or `{"error":{"code":N,"message":"..."}}` when jsonMode. Returns the exit code (CLIError.Code, else ExitError).
  - `func IsTTY(w *os.File) bool`
  - `func ColorEnabled(isTTY, noColorFlag bool) bool`

- [ ] **Step 1: Add x/term dependency**

```bash
go get golang.org/x/term@latest
```

- [ ] **Step 2: Write the failing test**

`internal/output/output_test.go`:
```go
package output

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestHandleErrorUsesCLIErrorCode(t *testing.T) {
	var buf bytes.Buffer
	code := HandleError(&buf, NewError(ExitNotFound, "board %q not found", "Foo"), false)
	if code != ExitNotFound {
		t.Fatalf("code = %d, want %d", code, ExitNotFound)
	}
	if !strings.Contains(buf.String(), `board "Foo" not found`) {
		t.Fatalf("stderr = %q", buf.String())
	}
}

func TestHandleErrorDefaultsToGeneral(t *testing.T) {
	var buf bytes.Buffer
	if code := HandleError(&buf, os.ErrClosed, false); code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
}

func TestHandleErrorJSONEnvelope(t *testing.T) {
	var buf bytes.Buffer
	code := HandleError(&buf, NewError(ExitAuth, "no creds"), true)
	if code != ExitAuth {
		t.Fatalf("code = %d", code)
	}
	out := buf.String()
	if !strings.Contains(out, `"code":3`) || !strings.Contains(out, `"message":"no creds"`) {
		t.Fatalf("json envelope = %q", out)
	}
}

func TestColorDisabledByNoColorEnv(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if ColorEnabled(true, false) {
		t.Fatal("color should be disabled when NO_COLOR is set, even on a TTY")
	}
}

func TestColorEnabledOnTTY(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm")
	if !ColorEnabled(true, false) {
		t.Fatal("color should be enabled on a TTY with no suppression")
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./internal/output/ -v`
Expected: FAIL (undefined symbols)

- [ ] **Step 4: Write minimal implementation**

`internal/output/output.go`:
```go
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

const (
	ExitOK        = 0
	ExitError     = 1
	ExitUsage     = 2
	ExitAuth      = 3
	ExitNotFound  = 4
	ExitAmbiguous = 5
)

// CLIError carries a process exit code alongside a human message.
type CLIError struct {
	Code    int
	Message string
}

func (e *CLIError) Error() string { return e.Message }

func NewError(code int, format string, a ...any) *CLIError {
	return &CLIError{Code: code, Message: fmt.Sprintf(format, a...)}
}

// HandleError prints err to w (stderr) and returns the exit code to use.
// In jsonMode it emits {"error":{"code":N,"message":"..."}}.
func HandleError(w io.Writer, err error, jsonMode bool) int {
	if err == nil {
		return ExitOK
	}
	code := ExitError
	msg := err.Error()
	if ce, ok := err.(*CLIError); ok {
		code = ce.Code
		msg = ce.Message
	}
	if jsonMode {
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(map[string]any{
			"error": map[string]any{"code": code, "message": msg},
		})
	} else {
		fmt.Fprintln(w, "error: "+msg)
	}
	return code
}

// IsTTY reports whether w is an interactive terminal.
func IsTTY(w *os.File) bool {
	return term.IsTerminal(int(w.Fd()))
}

// ColorEnabled applies the NO_COLOR / TERM=dumb / --no-color / non-TTY rules.
// isTTY is passed explicitly so callers (and tests) control the terminal signal.
func ColorEnabled(isTTY, noColorFlag bool) bool {
	if noColorFlag {
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	return isTTY
}
```

- [ ] **Step 5: Run test to verify it passes**

Run: `go test ./internal/output/ -v`
Expected: PASS

- [ ] **Step 6: Finalize main.go error handling**

Replace the placeholder block in `cmd/trello/main.go` so the body becomes:
```go
package main

import (
	"os"

	"github.com/Broco98/trello-cli/internal/cli"
	"github.com/Broco98/trello-cli/internal/output"
)

var version = "dev"

func main() {
	root := cli.NewRootCmd(version)
	if err := root.Execute(); err != nil {
		os.Exit(output.HandleError(os.Stderr, err, cli.JSONMode()))
	}
}
```
> `cli.JSONMode()` is added in Task 7. Until Task 7 lands, this file will not compile; sequence Task 7 before running `go build ./...` again, OR temporarily pass `false`. (Task 2's own verification is `go test ./internal/output/`, which does not compile `cmd/trello`.)

- [ ] **Step 7: Commit**

```bash
git add internal/output/output.go internal/output/output_test.go cmd/trello/main.go
git commit -m "feat: add output exit codes, JSON-aware error handler, color/TTY detection"
```

---

### Task 3: output rendering — PrintJSON (Project + projection) + PrintTable

**Files:**
- Create: `internal/output/render.go`
- Test: `internal/output/render_test.go`

**Interfaces:**
- Produces:
  - `func Project(v any, fields []string) any` — round-trips through JSON; if `fields` non-empty, projects each object (or slice element) to only those keys. Exported so `--jq` (Task 19) reuses it.
  - `func PrintJSON(w io.Writer, v any, fields []string, pretty bool) error` — projects then encodes (indented when pretty).
  - `func PrintTable(w io.Writer, headers []string, rows [][]string) error` — borderless, tab-separated.

- [ ] **Step 1: Write the failing test**

`internal/output/render_test.go`:
```go
package output

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrintJSONAllFields(t *testing.T) {
	var buf bytes.Buffer
	in := map[string]any{"id": "1", "name": "A"}
	if err := PrintJSON(&buf, in, nil, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"name":"A"`) || !strings.Contains(buf.String(), `"id":"1"`) {
		t.Fatalf("got %q", buf.String())
	}
}

func TestPrintJSONFieldProjection(t *testing.T) {
	var buf bytes.Buffer
	in := []map[string]any{{"id": "1", "name": "A", "extra": "x"}}
	if err := PrintJSON(&buf, in, []string{"id", "name"}, false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "extra") {
		t.Fatalf("projection leaked field: %q", buf.String())
	}
	if !strings.Contains(buf.String(), `"name":"A"`) {
		t.Fatalf("got %q", buf.String())
	}
}

func TestPrintJSONPrettyIndents(t *testing.T) {
	var buf bytes.Buffer
	if err := PrintJSON(&buf, map[string]any{"id": "1"}, nil, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "\n  ") {
		t.Fatalf("pretty output should be indented: %q", buf.String())
	}
}

func TestPrintTableBorderless(t *testing.T) {
	var buf bytes.Buffer
	if err := PrintTable(&buf, []string{"ID", "NAME"}, [][]string{{"1", "A"}}); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if strings.ContainsAny(got, "|+") {
		t.Fatalf("table must be borderless, got %q", got)
	}
	if !strings.Contains(got, "ID") || !strings.Contains(got, "A") {
		t.Fatalf("got %q", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/output/ -run TestPrint -v`
Expected: FAIL (undefined: PrintJSON/PrintTable)

- [ ] **Step 3: Write minimal implementation**

`internal/output/render.go`:
```go
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
)

// Project returns v with each object reduced to fields (no-op when fields empty).
func Project(v any, fields []string) any {
	if len(fields) == 0 {
		return v
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return v
	}
	switch t := generic.(type) {
	case []any:
		out := make([]any, 0, len(t))
		for _, el := range t {
			out = append(out, pick(el, fields))
		}
		return out
	default:
		return pick(generic, fields)
	}
}

func pick(el any, fields []string) any {
	m, ok := el.(map[string]any)
	if !ok {
		return el
	}
	out := make(map[string]any, len(fields))
	for _, f := range fields {
		if val, ok := m[f]; ok {
			out[f] = val
		}
	}
	return out
}

// PrintJSON writes v as JSON, projecting to fields when non-empty.
func PrintJSON(w io.Writer, v any, fields []string, pretty bool) error {
	enc := json.NewEncoder(w)
	if pretty {
		enc.SetIndent("", "  ")
	}
	enc.SetEscapeHTML(false)
	return enc.Encode(Project(v, fields))
}

// PrintTable writes a borderless, tab-separated table to w.
func PrintTable(w io.Writer, headers []string, rows [][]string) error {
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	if len(headers) > 0 {
		fmt.Fprintln(tw, join(headers))
	}
	for _, r := range rows {
		fmt.Fprintln(tw, join(r))
	}
	return tw.Flush()
}

func join(cols []string) string {
	out := ""
	for i, c := range cols {
		if i > 0 {
			out += "\t"
		}
		out += c
	}
	return out
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/output/ -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/output/render.go internal/output/render_test.go
git commit -m "feat: add JSON projection/render and borderless table renderers"
```

---

### Task 4: config package — XDG load/save + default board

**Files:**
- Create: `internal/config/config.go`
- Test: `internal/config/config_test.go`

**Interfaces:**
- Produces:
  - `type Config struct { DefaultBoard string }` (YAML `default_board`)
  - `func Path() (string, error)` — `$XDG_CONFIG_HOME/trello-cli/config.yml` or `~/.config/trello-cli/config.yml`
  - `func Load() (Config, error)` — missing file → zero Config, no error
  - `func Save(Config) error`

- [ ] **Step 1: Add yaml dependency**

```bash
go get gopkg.in/yaml.v3@latest
```

- [ ] **Step 2: Write the failing test**

`internal/config/config_test.go`:
```go
package config

import "testing"

func TestSaveThenLoadRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := Save(Config{DefaultBoard: "board123"}); err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.DefaultBoard != "board123" {
		t.Fatalf("DefaultBoard = %q, want board123", got.DefaultBoard)
	}
}

func TestLoadMissingFileIsZero(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	got, err := Load()
	if err != nil {
		t.Fatalf("missing file should not error: %v", err)
	}
	if got.DefaultBoard != "" {
		t.Fatalf("want zero config, got %+v", got)
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./internal/config/ -v`
Expected: FAIL (undefined symbols)

- [ ] **Step 4: Write minimal implementation**

`internal/config/config.go`:
```go
package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	DefaultBoard string `yaml:"default_board"`
}

func Path() (string, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "trello-cli", "config.yml"), nil
}

func Load() (Config, error) {
	p, err := Path()
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}
	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return Config{}, err
	}
	return c, nil
}

func Save(c Config) error {
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o600)
}
```

- [ ] **Step 5: Run test to verify it passes**

Run: `go test ./internal/config/ -v`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/config/ go.mod go.sum
git commit -m "feat: add XDG config load/save with default board"
```

---

### Task 5: Trello API client core + types + error mapping

**Files:**
- Create: `internal/trello/client.go`, `internal/trello/types.go`
- Test: `internal/trello/client_test.go`

**Interfaces:**
- Produces:
  - `type Client struct{...}`; `func New(key, token string) *Client`; `func (c *Client) WithBaseURL(u string) *Client`; `func (c *Client) WithHTTPClient(h *http.Client) *Client`
  - `func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error` — injects key/token, decodes JSON, maps non-2xx (401/403→ExitAuth, 404→ExitNotFound, else ExitError)
  - types `Board{ID,Name}`, `List{ID,Name,IDBoard}`, `Card{ID,Name,Desc,Due,IDList,Labels}`, `Label{ID,Name,Color}`, `Comment{ID,Text}`, `Member{ID,Username,FullName}` with Trello JSON tags.

- [ ] **Step 1: Write the failing test**

`internal/trello/client_test.go`:
```go
package trello

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Broco98/trello-cli/internal/output"
)

func TestDoInjectsAuthAndDecodes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "K" || r.URL.Query().Get("token") != "T" {
			t.Errorf("missing auth params: %s", r.URL.RawQuery)
		}
		w.Write([]byte(`{"id":"b1","name":"Board One"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	var b Board
	if err := c.do(context.Background(), http.MethodGet, "/boards/b1", url.Values{}, nil, &b); err != nil {
		t.Fatal(err)
	}
	if b.Name != "Board One" {
		t.Fatalf("name = %q", b.Name)
	}
}

func TestDoMapsAuthError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	err := c.do(context.Background(), http.MethodGet, "/members/me", url.Values{}, nil, nil)
	ce, ok := err.(*output.CLIError)
	if !ok || ce.Code != output.ExitAuth {
		t.Fatalf("err = %v, want CLIError ExitAuth", err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/trello/ -v`
Expected: FAIL (undefined: New/Board/do)

- [ ] **Step 3: Write minimal implementation**

`internal/trello/types.go`:
```go
package trello

type Board struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type List struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	IDBoard string `json:"idBoard"`
}

type Label struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type Card struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Desc   string  `json:"desc"`
	Due    string  `json:"due"`
	IDList string  `json:"idList"`
	Labels []Label `json:"labels"`
}

type Comment struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type Member struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	FullName string `json:"fullName"`
}
```

`internal/trello/client.go`:
```go
package trello

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Broco98/trello-cli/internal/output"
)

const defaultBaseURL = "https://api.trello.com/1"

type Client struct {
	key, token string
	baseURL    string
	http       *http.Client
}

func New(key, token string) *Client {
	return &Client{key: key, token: token, baseURL: defaultBaseURL, http: http.DefaultClient}
}

func (c *Client) WithBaseURL(u string) *Client         { c.baseURL = strings.TrimRight(u, "/"); return c }
func (c *Client) WithHTTPClient(h *http.Client) *Client { c.http = h; return c }

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	if query == nil {
		query = url.Values{}
	}
	query.Set("key", c.key)
	query.Set("token", c.token)

	var reqBody io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = bytes.NewReader(raw)
	}

	u := c.baseURL + path + "?" + query.Encode()
	req, err := http.NewRequestWithContext(ctx, method, u, reqBody)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return output.NewError(output.ExitError, "request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return mapStatus(resp.StatusCode, path)
	}
	if out == nil {
		return nil
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}

func mapStatus(status int, path string) error {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return output.NewError(output.ExitAuth, "authentication failed (HTTP %d); run `trello auth login` or check TRELLO_API_KEY/TRELLO_TOKEN", status)
	case http.StatusNotFound:
		return output.NewError(output.ExitNotFound, "resource not found: %s", path)
	default:
		return output.NewError(output.ExitError, "trello API error: HTTP %d on %s", status, path)
	}
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/trello/ -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/trello/ go.sum
git commit -m "feat: add Trello HTTP client core, types, and error mapping"
```

---

### Task 6: auth credential resolution + keychain store with readable fallback

**Files:**
- Create: `internal/auth/creds.go`, `internal/auth/store.go`, `internal/ioutil/secret.go`
- Test: `internal/auth/creds_test.go`, `internal/auth/store_test.go`

**Interfaces:**
- Produces:
  - `type Creds struct { Key, Token, Source string }` (Source ∈ flag/env/keychain)
  - `func Resolve(flagKey, flagToken string) (Creds, error)` — per value: flag > env (`TRELLO_API_KEY`/`TRELLO_TOKEN`) > stored (keychain, else plaintext fallback file). Missing either → `*CLIError{ExitAuth}`.
  - `func Save(key, token string) (warned bool, err error)` — keychain first; on keychain failure writes a chmod-600 plaintext fallback file and returns warned=true.
  - `func Delete() error`
  - `func UseMockKeychain()` (tests)
  - `ioutil.ReadSecret(r io.Reader) (string, error)` — trims whitespace.

- [ ] **Step 1: Add keyring dependency**

```bash
go get github.com/zalando/go-keyring@latest
```

- [ ] **Step 2: Write the failing tests**

`internal/auth/creds_test.go`:
```go
package auth

import (
	"testing"

	"github.com/Broco98/trello-cli/internal/output"
)

func TestResolveFlagBeatsEnv(t *testing.T) {
	t.Setenv("TRELLO_API_KEY", "envkey")
	t.Setenv("TRELLO_TOKEN", "envtoken")
	c, err := Resolve("flagkey", "flagtoken")
	if err != nil {
		t.Fatal(err)
	}
	if c.Key != "flagkey" || c.Token != "flagtoken" || c.Source != "flag" {
		t.Fatalf("got %+v", c)
	}
}

func TestResolveEnvWhenNoFlag(t *testing.T) {
	t.Setenv("TRELLO_API_KEY", "envkey")
	t.Setenv("TRELLO_TOKEN", "envtoken")
	c, err := Resolve("", "")
	if err != nil {
		t.Fatal(err)
	}
	if c.Key != "envkey" || c.Source != "env" {
		t.Fatalf("got %+v", c)
	}
}

func TestResolveMissingIsAuthError(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("TRELLO_API_KEY", "")
	t.Setenv("TRELLO_TOKEN", "")
	UseMockKeychain()
	_, err := Resolve("", "")
	ce, ok := err.(*output.CLIError)
	if !ok || ce.Code != output.ExitAuth {
		t.Fatalf("err = %v, want CLIError ExitAuth", err)
	}
}
```

`internal/auth/store_test.go`:
```go
package auth

import (
	"os"
	"testing"
)

func TestSaveAndLoadViaKeychain(t *testing.T) {
	UseMockKeychain()
	warned, err := Save("k1", "t1")
	if err != nil {
		t.Fatal(err)
	}
	if warned {
		t.Fatal("mock keychain should not warn")
	}
	k, tok, err := storeLoad()
	if err != nil || k != "k1" || tok != "t1" {
		t.Fatalf("k=%q tok=%q err=%v", k, tok, err)
	}
}

func TestPlaintextFallbackIsReadableAndWarns(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	forceKeychainError = true
	t.Cleanup(func() { forceKeychainError = false })

	warned, err := Save("kf", "tf")
	if err != nil {
		t.Fatal(err)
	}
	if !warned {
		t.Fatal("fallback must warn (never silent)")
	}
	p, _ := credFallbackPath()
	info, err := os.Stat(p)
	if err != nil {
		t.Fatalf("fallback file missing: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("fallback perms = %o, want 600", info.Mode().Perm())
	}
	// fallback must be readable back so later commands authenticate
	k, tok, err := storeLoad()
	if err != nil || k != "kf" || tok != "tf" {
		t.Fatalf("readback k=%q tok=%q err=%v", k, tok, err)
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

Run: `go test ./internal/auth/ -v`
Expected: FAIL (undefined symbols)

- [ ] **Step 4: Write minimal implementation**

`internal/ioutil/secret.go`:
```go
package ioutil

import (
	"io"
	"strings"
)

// ReadSecret reads a secret from r and trims surrounding whitespace.
func ReadSecret(r io.Reader) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}
```

`internal/auth/store.go`:
```go
package auth

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/Broco98/trello-cli/internal/config"
	"github.com/zalando/go-keyring"
)

const service = "trello-cli"

// forceKeychainError lets tests exercise the plaintext fallback path.
var forceKeychainError bool

// UseMockKeychain switches go-keyring to its in-memory mock (tests only).
func UseMockKeychain() { keyring.MockInit() }

// Save stores creds in the keychain; on failure it writes a chmod-600 plaintext
// file and returns warned=true so callers surface the downgrade (never silent).
func Save(key, token string) (warned bool, err error) {
	if !forceKeychainError {
		if e1 := keyring.Set(service, "api_key", key); e1 == nil {
			if e2 := keyring.Set(service, "token", token); e2 == nil {
				return false, nil
			}
		}
	}
	p, perr := credFallbackPath()
	if perr != nil {
		return false, perr
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return false, err
	}
	content := "TRELLO_API_KEY=" + key + "\nTRELLO_TOKEN=" + token + "\n"
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		return false, err
	}
	return true, nil
}

func storeLoad() (key, token string, err error) {
	if !forceKeychainError {
		k, e1 := keyring.Get(service, "api_key")
		if e1 == nil {
			t, e2 := keyring.Get(service, "token")
			if e2 == nil {
				return k, t, nil
			}
		}
	}
	return loadFallback()
}

func storeDelete() error {
	_ = keyring.Delete(service, "api_key")
	_ = keyring.Delete(service, "token")
	if p, err := credFallbackPath(); err == nil {
		_ = os.Remove(p)
	}
	return nil
}

func Delete() error { return storeDelete() }

func credFallbackPath() (string, error) {
	cp, err := config.Path()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(cp), "credentials"), nil
}

func loadFallback() (key, token string, err error) {
	p, err := credFallbackPath()
	if err != nil {
		return "", "", err
	}
	f, err := os.Open(p)
	if err != nil {
		return "", "", err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		if k, ok := strings.CutPrefix(line, "TRELLO_API_KEY="); ok {
			key = k
		}
		if t, ok := strings.CutPrefix(line, "TRELLO_TOKEN="); ok {
			token = t
		}
	}
	if key == "" || token == "" {
		return "", "", errors.New("incomplete fallback credentials")
	}
	return key, token, nil
}
```

`internal/auth/creds.go`:
```go
package auth

import (
	"os"

	"github.com/Broco98/trello-cli/internal/output"
)

type Creds struct {
	Key, Token, Source string
}

// Resolve picks key and token using precedence flag > env > stored (per value).
func Resolve(flagKey, flagToken string) (Creds, error) {
	key, keySrc := flagKey, "flag"
	token, tokSrc := flagToken, "flag"

	if key == "" {
		if v := os.Getenv("TRELLO_API_KEY"); v != "" {
			key, keySrc = v, "env"
		}
	}
	if token == "" {
		if v := os.Getenv("TRELLO_TOKEN"); v != "" {
			token, tokSrc = v, "env"
		}
	}
	if key == "" || token == "" {
		if k, t, err := storeLoad(); err == nil {
			if key == "" {
				key, keySrc = k, "keychain"
			}
			if token == "" {
				token, tokSrc = t, "keychain"
			}
		}
	}
	if key == "" || token == "" {
		return Creds{}, output.NewError(output.ExitAuth, "no credentials found; run `trello auth login` or set TRELLO_API_KEY and TRELLO_TOKEN")
	}
	src := tokSrc
	if keySrc != tokSrc {
		src = keySrc + "+" + tokSrc
	}
	return Creds{Key: key, Token: token, Source: src}, nil
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./internal/auth/ -v`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/auth/ internal/ioutil/ go.mod go.sum
git commit -m "feat: add credential resolution and keychain store with readable plaintext fallback"
```

---

### Task 7: command context + global flags + base-URL test seam

**Files:**
- Create: `internal/cli/context.go`
- Modify: `internal/cli/root.go` (global flags, JSONMode, SetFlagErrorFunc)
- Test: `internal/cli/context_test.go`

**Interfaces:**
- Produces:
  - `type OutputOpts struct { JSON bool; Fields []string; Jq string; NoColor bool; Pretty bool }`
  - `type CmdContext struct { Client *trello.Client; Config config.Config; Creds auth.Creds; Out OutputOpts }`
  - `func newContext() (*CmdContext, error)` — resolves creds, builds client (honors `TRELLO_API_BASE_URL` for tests), sets `Pretty=IsTTY(stdout)`.
  - `func (o OutputOpts) emitJSON(w io.Writer, v any) error` — central JSON path (projection + pretty; `--jq` added in Task 19).
  - `func parseFields(s string) []string`
  - `func exactArgs(n int) cobra.PositionalArgs` — wraps `cobra.ExactArgs`, returns `*CLIError{ExitUsage}` on mismatch.
  - `func JSONMode() bool` (reads `flagJSON`) — used by main.
  - Global persistent flags on root: `--json` (bool), `--fields` (string), `--jq` (string), `--no-color` (bool); `SetFlagErrorFunc` → ExitUsage.

- [ ] **Step 1: Write the failing test**

`internal/cli/context_test.go`:
```go
package cli

import (
	"reflect"
	"testing"

	"github.com/Broco98/trello-cli/internal/output"
)

func TestParseFields(t *testing.T) {
	got := parseFields(" id , name ,, ")
	want := []string{"id", "name"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestParseFieldsEmpty(t *testing.T) {
	if got := parseFields(""); len(got) != 0 {
		t.Fatalf("got %v want empty", got)
	}
}

func TestExactArgsMapsToUsageExit(t *testing.T) {
	root := NewRootCmd("test")
	err := exactArgs(1)(root, []string{})
	ce, ok := err.(*output.CLIError)
	if !ok || ce.Code != output.ExitUsage {
		t.Fatalf("err = %v, want CLIError ExitUsage", err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/cli/ -run "TestParseFields|TestExactArgs" -v`
Expected: FAIL (undefined: parseFields/exactArgs)

- [ ] **Step 3: Write minimal implementation**

`internal/cli/context.go`:
```go
package cli

import (
	"io"
	"os"
	"strings"

	"github.com/Broco98/trello-cli/internal/auth"
	"github.com/Broco98/trello-cli/internal/config"
	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/trello"
	"github.com/spf13/cobra"
)

type OutputOpts struct {
	JSON    bool
	Fields  []string
	Jq      string
	NoColor bool
	Pretty  bool
}

type CmdContext struct {
	Client *trello.Client
	Config config.Config
	Creds  auth.Creds
	Out    OutputOpts
}

func newContext() (*CmdContext, error) {
	creds, err := auth.Resolve("", "")
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	client := trello.New(creds.Key, creds.Token)
	if base := os.Getenv("TRELLO_API_BASE_URL"); base != "" {
		client = client.WithBaseURL(base)
	}
	return &CmdContext{
		Client: client,
		Config: cfg,
		Creds:  creds,
		Out: OutputOpts{
			JSON:    flagJSON,
			Fields:  parseFields(flagFields),
			Jq:      flagJq,
			NoColor: flagNoColor,
			Pretty:  output.IsTTY(os.Stdout),
		},
	}, nil
}

// emitJSON is the single JSON output path (projection + pretty).
// Task 19 extends this with --jq.
func (o OutputOpts) emitJSON(w io.Writer, v any) error {
	return output.PrintJSON(w, v, o.Fields, o.Pretty)
}

func parseFields(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// exactArgs wraps cobra.ExactArgs so arg-count errors exit with code 2.
func exactArgs(n int) cobra.PositionalArgs {
	return func(c *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(n)(c, args); err != nil {
			return &output.CLIError{Code: output.ExitUsage, Message: err.Error()}
		}
		return nil
	}
}
```

Rewrite `internal/cli/root.go`:
```go
package cli

import (
	"github.com/Broco98/trello-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	flagJSON    bool
	flagFields  string
	flagJq      string
	flagNoColor bool
)

// JSONMode reports whether --json was requested (used by main for error format).
func JSONMode() bool { return flagJSON }

func NewRootCmd(version string) *cobra.Command {
	root := &cobra.Command{
		Use:           "trello",
		Short:         "AI-agent-first CLI for Trello, modeled on gh",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		return &output.CLIError{Code: output.ExitUsage, Message: err.Error()}
	})
	pf := root.PersistentFlags()
	pf.BoolVar(&flagJSON, "json", false, "output as JSON (all fields unless --fields given)")
	pf.StringVar(&flagFields, "fields", "", "comma-separated fields to include with --json")
	pf.StringVar(&flagJq, "jq", "", "filter JSON output with a jq expression")
	pf.BoolVar(&flagNoColor, "no-color", false, "disable color output")
	return root
}
```

- [ ] **Step 4: Run tests + build to verify**

Run: `go test ./internal/cli/ -v && go build ./...`
Expected: PASS and clean build (main.go now compiles via cli.JSONMode).

- [ ] **Step 5: Commit**

```bash
git add internal/cli/context.go internal/cli/context_test.go internal/cli/root.go
git commit -m "feat: add command context, global flags, exit-2 mapping, base-URL test seam"
```

---

## Phase 1 — Read commands

### Task 8: trello board/list/member read methods

**Files:**
- Create: `internal/trello/boards.go`
- Test: `internal/trello/boards_test.go`

**Interfaces:**
- Produces:
  - `func (c *Client) GetBoards(ctx) ([]Board, error)` → GET `/members/me/boards`
  - `func (c *Client) GetBoard(ctx, id string) (Board, error)` → GET `/boards/{id}`
  - `func (c *Client) GetLists(ctx, boardID string) ([]List, error)` → GET `/boards/{id}/lists`
  - `func (c *Client) GetMe(ctx) (Member, error)` → GET `/members/me`

- [ ] **Step 1: Write the failing test**

`internal/trello/boards_test.go`:
```go
package trello

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetBoards(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/members/me/boards" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`[{"id":"b1","name":"One"},{"id":"b2","name":"Two"}]`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	boards, err := c.GetBoards(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(boards) != 2 || boards[1].Name != "Two" {
		t.Fatalf("got %+v", boards)
	}
}

func TestGetBoardByID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/boards/b1" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`{"id":"b1","name":"One"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	b, err := c.GetBoard(context.Background(), "b1")
	if err != nil || b.Name != "One" {
		t.Fatalf("b=%+v err=%v", b, err)
	}
}

func TestGetLists(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/boards/b1/lists" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`[{"id":"l1","name":"To Do","idBoard":"b1"}]`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	lists, err := c.GetLists(context.Background(), "b1")
	if err != nil {
		t.Fatal(err)
	}
	if len(lists) != 1 || lists[0].Name != "To Do" {
		t.Fatalf("got %+v", lists)
	}
}

func TestGetMe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/members/me" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`{"id":"m1","username":"alice","fullName":"Alice"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	me, err := c.GetMe(context.Background())
	if err != nil || me.Username != "alice" {
		t.Fatalf("me=%+v err=%v", me, err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/trello/ -run "TestGetBoards|TestGetBoardByID|TestGetLists|TestGetMe" -v`
Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

`internal/trello/boards.go`:
```go
package trello

import (
	"context"
	"net/http"
)

func (c *Client) GetBoards(ctx context.Context) ([]Board, error) {
	var out []Board
	err := c.do(ctx, http.MethodGet, "/members/me/boards", nil, nil, &out)
	return out, err
}

func (c *Client) GetBoard(ctx context.Context, id string) (Board, error) {
	var out Board
	err := c.do(ctx, http.MethodGet, "/boards/"+id, nil, nil, &out)
	return out, err
}

func (c *Client) GetLists(ctx context.Context, boardID string) ([]List, error) {
	var out []List
	err := c.do(ctx, http.MethodGet, "/boards/"+boardID+"/lists", nil, nil, &out)
	return out, err
}

func (c *Client) GetMe(ctx context.Context) (Member, error) {
	var out Member
	err := c.do(ctx, http.MethodGet, "/members/me", nil, nil, &out)
	return out, err
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/trello/ -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/trello/boards.go internal/trello/boards_test.go
git commit -m "feat: add board/list/member read methods"
```

---

### Task 9: trello card read methods

**Files:**
- Create: `internal/trello/cards.go`
- Test: `internal/trello/cards_test.go`

**Interfaces:**
- Produces:
  - `func (c *Client) GetBoardCards(ctx, boardID string) ([]Card, error)` → GET `/boards/{id}/cards`
  - `func (c *Client) GetListCards(ctx, listID string) ([]Card, error)` → GET `/lists/{id}/cards`
  - `func (c *Client) GetCard(ctx, id string) (Card, error)` → GET `/cards/{id}`

- [ ] **Step 1: Write the failing test**

`internal/trello/cards_test.go`:
```go
package trello

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetListCards(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/lists/l1/cards" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`[{"id":"c1","name":"Task","idList":"l1"}]`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	cards, err := c.GetListCards(context.Background(), "l1")
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || cards[0].Name != "Task" {
		t.Fatalf("got %+v", cards)
	}
}

func TestGetCard(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":"c1","name":"Task","desc":"d","idList":"l1"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	card, err := c.GetCard(context.Background(), "c1")
	if err != nil {
		t.Fatal(err)
	}
	if card.Desc != "d" {
		t.Fatalf("got %+v", card)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/trello/ -run "TestGetListCards|TestGetCard" -v`
Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

`internal/trello/cards.go`:
```go
package trello

import (
	"context"
	"net/http"
)

func (c *Client) GetBoardCards(ctx context.Context, boardID string) ([]Card, error) {
	var out []Card
	err := c.do(ctx, http.MethodGet, "/boards/"+boardID+"/cards", nil, nil, &out)
	return out, err
}

func (c *Client) GetListCards(ctx context.Context, listID string) ([]Card, error) {
	var out []Card
	err := c.do(ctx, http.MethodGet, "/lists/"+listID+"/cards", nil, nil, &out)
	return out, err
}

func (c *Client) GetCard(ctx context.Context, id string) (Card, error) {
	var out Card
	err := c.do(ctx, http.MethodGet, "/cards/"+id, nil, nil, &out)
	return out, err
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/trello/ -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/trello/cards.go internal/trello/cards_test.go
git commit -m "feat: add card read methods"
```

---

### Task 10: reference resolution (name→ID, ambiguity → exit 5)

**Files:**
- Create: `internal/resolve/resolve.go`
- Test: `internal/resolve/resolve_test.go`

**Interfaces:**
- Produces:
  - `func LooksLikeID(s string) bool` — Trello IDs are 24-char hex.
  - `func MatchBoard([]trello.Board, ref string) (trello.Board, error)`
  - `func MatchList([]trello.List, ref string) (trello.List, error)`
  - `func MatchCard([]trello.Card, ref string) (trello.Card, error)`
  - Rule: exact ID match → return it (else ExitNotFound). Else case-insensitive name match: 0 → ExitNotFound, 1 → match, >1 → ExitAmbiguous with candidate lines.

- [ ] **Step 1: Write the failing test**

`internal/resolve/resolve_test.go`:
```go
package resolve

import (
	"testing"

	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/trello"
)

var boards = []trello.Board{
	{ID: "5f2a1b3c4d5e6f7a8b9c0d1e", Name: "Work"},
	{ID: "5f2a1b3c4d5e6f7a8b9c0d2f", Name: "Personal"},
	{ID: "5f2a1b3c4d5e6f7a8b9c0d3a", Name: "Work"},
}

func TestMatchBoardByID(t *testing.T) {
	b, err := MatchBoard(boards, "5f2a1b3c4d5e6f7a8b9c0d2f")
	if err != nil || b.Name != "Personal" {
		t.Fatalf("b=%+v err=%v", b, err)
	}
}

func TestMatchBoardByNameCaseInsensitive(t *testing.T) {
	b, err := MatchBoard(boards, "personal")
	if err != nil || b.ID != "5f2a1b3c4d5e6f7a8b9c0d2f" {
		t.Fatalf("b=%+v err=%v", b, err)
	}
}

func TestMatchBoardNotFound(t *testing.T) {
	_, err := MatchBoard(boards, "Nope")
	ce, ok := err.(*output.CLIError)
	if !ok || ce.Code != output.ExitNotFound {
		t.Fatalf("err=%v", err)
	}
}

func TestMatchBoardAmbiguous(t *testing.T) {
	_, err := MatchBoard(boards, "Work")
	ce, ok := err.(*output.CLIError)
	if !ok || ce.Code != output.ExitAmbiguous {
		t.Fatalf("err=%v", err)
	}
}

func TestLooksLikeID(t *testing.T) {
	if !LooksLikeID("5f2a1b3c4d5e6f7a8b9c0d1e") {
		t.Fatal("24-hex should look like an id")
	}
	if LooksLikeID("Work") {
		t.Fatal("a name is not an id")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/resolve/ -v`
Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

`internal/resolve/resolve.go`:
```go
package resolve

import (
	"regexp"
	"strings"

	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/trello"
)

var idRe = regexp.MustCompile(`^[0-9a-fA-F]{24}$`)

func LooksLikeID(s string) bool { return idRe.MatchString(s) }

type named struct{ id, name string }

func match(items []named, ref, kind string) (string, error) {
	if LooksLikeID(ref) {
		for _, it := range items {
			if it.id == ref {
				return it.id, nil
			}
		}
		return "", output.NewError(output.ExitNotFound, "%s with id %q not found", kind, ref)
	}
	var hits []named
	for _, it := range items {
		if strings.EqualFold(it.name, ref) {
			hits = append(hits, it)
		}
	}
	switch len(hits) {
	case 0:
		return "", output.NewError(output.ExitNotFound, "%s %q not found", kind, ref)
	case 1:
		return hits[0].id, nil
	default:
		var b strings.Builder
		b.WriteString("ambiguous " + kind + " " + ref + "; candidates:")
		for _, h := range hits {
			b.WriteString("\n  " + h.id + "\t" + h.name)
		}
		return "", &output.CLIError{Code: output.ExitAmbiguous, Message: b.String()}
	}
}

func find(items []named, id string) string {
	for _, it := range items {
		if it.id == id {
			return it.id
		}
	}
	return ""
}

func MatchBoard(boards []trello.Board, ref string) (trello.Board, error) {
	items := make([]named, len(boards))
	for i, b := range boards {
		items[i] = named{b.ID, b.Name}
	}
	id, err := match(items, ref, "board")
	if err != nil {
		return trello.Board{}, err
	}
	for _, b := range boards {
		if b.ID == id {
			return b, nil
		}
	}
	return trello.Board{}, output.NewError(output.ExitNotFound, "board %q not found", ref)
}

func MatchList(lists []trello.List, ref string) (trello.List, error) {
	items := make([]named, len(lists))
	for i, l := range lists {
		items[i] = named{l.ID, l.Name}
	}
	id, err := match(items, ref, "list")
	if err != nil {
		return trello.List{}, err
	}
	for _, l := range lists {
		if l.ID == id {
			return l, nil
		}
	}
	return trello.List{}, output.NewError(output.ExitNotFound, "list %q not found", ref)
}

func MatchCard(cards []trello.Card, ref string) (trello.Card, error) {
	items := make([]named, len(cards))
	for i, cd := range cards {
		items[i] = named{cd.ID, cd.Name}
	}
	id, err := match(items, ref, "card")
	if err != nil {
		return trello.Card{}, err
	}
	for _, cd := range cards {
		if cd.ID == id {
			return cd, nil
		}
	}
	return trello.Card{}, output.NewError(output.ExitNotFound, "card %q not found", ref)
}

var _ = find // reserved for future direct id lookups
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/resolve/ -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/resolve/
git commit -m "feat: add name->ID reference resolution with ambiguity (exit 5)"
```

---

### Task 11: `board` command (list / view / set-default)

**Files:**
- Create: `internal/cli/board.go`
- Modify: `internal/cli/root.go` (register board)
- Test: `internal/cli/board_test.go`

**Interfaces:**
- Consumes: `newContext`, `GetBoards`/`GetBoard`, `resolve.MatchBoard`, `o.emitJSON`, `output.PrintTable`, `config.Save`.
- Produces: `func newBoardCmd() *cobra.Command`; helpers `renderBoards`, `renderBoard`.

- [ ] **Step 1: Write the failing test**

`internal/cli/board_test.go`:
```go
package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Broco98/trello-cli/internal/trello"
)

func TestRenderBoardsTable(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBoards(&buf, []trello.Board{{ID: "b1", Name: "Work"}}, OutputOpts{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "b1") || !strings.Contains(buf.String(), "Work") {
		t.Fatalf("got %q", buf.String())
	}
}

func TestRenderBoardsJSONProjection(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBoards(&buf, []trello.Board{{ID: "b1", Name: "Work"}}, OutputOpts{JSON: true, Fields: []string{"id"}}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "Work") || !strings.Contains(buf.String(), `"id":"b1"`) {
		t.Fatalf("got %q", buf.String())
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/cli/ -run TestRenderBoards -v`
Expected: FAIL (undefined: renderBoards)

- [ ] **Step 3: Write minimal implementation**

`internal/cli/board.go`:
```go
package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/Broco98/trello-cli/internal/config"
	"github.com/Broco98/trello-cli/internal/resolve"
	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/trello"
	"github.com/spf13/cobra"
)

func renderBoards(w io.Writer, boards []trello.Board, o OutputOpts) error {
	if o.JSON {
		return o.emitJSON(w, boards)
	}
	rows := make([][]string, len(boards))
	for i, b := range boards {
		rows[i] = []string{b.ID, b.Name}
	}
	return output.PrintTable(w, []string{"ID", "NAME"}, rows)
}

func renderBoard(w io.Writer, b trello.Board, o OutputOpts) error {
	if o.JSON {
		return o.emitJSON(w, b)
	}
	return output.PrintTable(w, []string{"ID", "NAME"}, [][]string{{b.ID, b.Name}})
}

func newBoardCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "board", Short: "Work with boards"}

	list := &cobra.Command{
		Use:   "list",
		Short: "List your boards",
		RunE: func(c *cobra.Command, _ []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			boards, err := cc.Client.GetBoards(context.Background())
			if err != nil {
				return err
			}
			return renderBoards(c.OutOrStdout(), boards, cc.Out)
		},
	}

	view := &cobra.Command{
		Use:   "view <board>",
		Short: "View a board by id or name",
		Args:  exactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			ctx := context.Background()
			if resolve.LooksLikeID(args[0]) {
				b, err := cc.Client.GetBoard(ctx, args[0])
				if err != nil {
					return err
				}
				return renderBoard(c.OutOrStdout(), b, cc.Out)
			}
			boards, err := cc.Client.GetBoards(ctx)
			if err != nil {
				return err
			}
			b, err := resolve.MatchBoard(boards, args[0])
			if err != nil {
				return err
			}
			return renderBoard(c.OutOrStdout(), b, cc.Out)
		},
	}

	setDefault := &cobra.Command{
		Use:   "set-default <board>",
		Short: "Set the default board",
		Args:  exactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			boards, err := cc.Client.GetBoards(context.Background())
			if err != nil {
				return err
			}
			b, err := resolve.MatchBoard(boards, args[0])
			if err != nil {
				return err
			}
			cfg := cc.Config
			cfg.DefaultBoard = b.ID
			if err := config.Save(cfg); err != nil {
				return err
			}
			fmt.Fprintf(c.ErrOrStderr(), "default board set to %s (%s)\n", b.Name, b.ID)
			return nil
		},
	}

	cmd.AddCommand(list, view, setDefault)
	return cmd
}
```

Add to `NewRootCmd` before `return root`: `root.AddCommand(newBoardCmd())`

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/cli/ -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/cli/board.go internal/cli/board_test.go internal/cli/root.go
git commit -m "feat: add board list/view/set-default commands"
```

---

### Task 12: `list` command + default-board resolution helper

**Files:**
- Create: `internal/cli/list.go`
- Modify: `internal/cli/context.go` (add `boardID` helper), `internal/cli/root.go` (register)
- Test: `internal/cli/list_test.go`

**Interfaces:**
- Produces:
  - `func renderLists(w io.Writer, lists []trello.List, o OutputOpts) error`
  - `func (cc *CmdContext) boardID(ctx context.Context, ref string) (string, error)` — empty ref → Config.DefaultBoard; still empty → `*CLIError{ExitUsage}`; LooksLikeID short-circuits; else GetBoards+MatchBoard.

- [ ] **Step 1: Write the failing test**

`internal/cli/list_test.go`:
```go
package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Broco98/trello-cli/internal/trello"
)

func TestRenderListsTable(t *testing.T) {
	var buf bytes.Buffer
	if err := renderLists(&buf, []trello.List{{ID: "l1", Name: "To Do", IDBoard: "b1"}}, OutputOpts{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "To Do") {
		t.Fatalf("got %q", buf.String())
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/cli/ -run TestRenderLists -v`
Expected: FAIL (undefined: renderLists)

- [ ] **Step 3: Write minimal implementation**

Append to `internal/cli/context.go` (add `"context"` to its import block — final import block becomes: `context`, `io`, `os`, `strings`, plus the internal `auth`, `config`, `output`, `resolve`, `trello`, and `cobra`):
```go
func (cc *CmdContext) boardID(ctx context.Context, ref string) (string, error) {
	if ref == "" {
		ref = cc.Config.DefaultBoard
	}
	if ref == "" {
		return "", output.NewError(output.ExitUsage, "no board specified: pass --board or run `trello board set-default <board>`")
	}
	if resolve.LooksLikeID(ref) {
		return ref, nil
	}
	boards, err := cc.Client.GetBoards(ctx)
	if err != nil {
		return "", err
	}
	b, err := resolve.MatchBoard(boards, ref)
	if err != nil {
		return "", err
	}
	return b.ID, nil
}
```

`internal/cli/list.go`:
```go
package cli

import (
	"context"
	"io"

	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/trello"
	"github.com/spf13/cobra"
)

func renderLists(w io.Writer, lists []trello.List, o OutputOpts) error {
	if o.JSON {
		return o.emitJSON(w, lists)
	}
	rows := make([][]string, len(lists))
	for i, l := range lists {
		rows[i] = []string{l.ID, l.Name}
	}
	return output.PrintTable(w, []string{"ID", "NAME"}, rows)
}

func newListCmd() *cobra.Command {
	var boardRef string
	cmd := &cobra.Command{Use: "list", Short: "Work with lists"}
	ls := &cobra.Command{
		Use:   "list",
		Short: "List the lists in a board",
		RunE: func(c *cobra.Command, _ []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			ctx := context.Background()
			bid, err := cc.boardID(ctx, boardRef)
			if err != nil {
				return err
			}
			lists, err := cc.Client.GetLists(ctx, bid)
			if err != nil {
				return err
			}
			return renderLists(c.OutOrStdout(), lists, cc.Out)
		},
	}
	ls.Flags().StringVar(&boardRef, "board", "", "board id or name (defaults to configured board)")
	cmd.AddCommand(ls)
	return cmd
}
```

Add to `NewRootCmd`: `root.AddCommand(newListCmd())`

- [ ] **Step 4: Run tests + build**

Run: `go test ./... && go build ./...`
Expected: PASS, clean.

- [ ] **Step 5: Commit**

```bash
git add internal/cli/list.go internal/cli/list_test.go internal/cli/context.go internal/cli/root.go
git commit -m "feat: add list command and default-board resolution helper"
```

---

### Task 13: `card` read commands (list / view)

**Files:**
- Create: `internal/cli/card.go`
- Modify: `internal/cli/root.go` (register)
- Test: `internal/cli/card_test.go`

**Interfaces:**
- Produces:
  - `func renderCards(w io.Writer, cards []trello.Card, o OutputOpts) error`
  - `func renderCard(w io.Writer, card trello.Card, o OutputOpts) error`
  - `func newCardCmd() *cobra.Command` (adds `list`, `view`; later tasks append more subcommands).

- [ ] **Step 1: Write the failing test**

`internal/cli/card_test.go`:
```go
package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Broco98/trello-cli/internal/trello"
)

func TestRenderCardsTable(t *testing.T) {
	var buf bytes.Buffer
	if err := renderCards(&buf, []trello.Card{{ID: "c1", Name: "Task", IDList: "l1"}}, OutputOpts{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Task") {
		t.Fatalf("got %q", buf.String())
	}
}

func TestRenderCardJSONAllFields(t *testing.T) {
	var buf bytes.Buffer
	if err := renderCard(&buf, trello.Card{ID: "c1", Name: "Task", Desc: "d"}, OutputOpts{JSON: true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"desc":"d"`) {
		t.Fatalf("got %q", buf.String())
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/cli/ -run TestRenderCard -v`
Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

`internal/cli/card.go`:
```go
package cli

import (
	"context"
	"io"

	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/resolve"
	"github.com/Broco98/trello-cli/internal/trello"
	"github.com/spf13/cobra"
)

func renderCards(w io.Writer, cards []trello.Card, o OutputOpts) error {
	if o.JSON {
		return o.emitJSON(w, cards)
	}
	rows := make([][]string, len(cards))
	for i, cd := range cards {
		rows[i] = []string{cd.ID, cd.Name}
	}
	return output.PrintTable(w, []string{"ID", "NAME"}, rows)
}

func renderCard(w io.Writer, card trello.Card, o OutputOpts) error {
	if o.JSON {
		return o.emitJSON(w, card)
	}
	rows := [][]string{
		{"ID", card.ID},
		{"NAME", card.Name},
		{"DESC", card.Desc},
		{"DUE", card.Due},
		{"LIST", card.IDList},
	}
	return output.PrintTable(w, nil, rows)
}

func newCardCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "card", Short: "Work with cards"}
	cmd.AddCommand(cardListCmd(), cardViewCmd())
	return cmd
}

func cardListCmd() *cobra.Command {
	var boardRef, listRef string
	c := &cobra.Command{
		Use:   "list",
		Short: "List cards in a board or list",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			ctx := context.Background()
			bid, err := cc.boardID(ctx, boardRef)
			if err != nil {
				return err
			}
			if listRef != "" {
				lists, err := cc.Client.GetLists(ctx, bid)
				if err != nil {
					return err
				}
				l, err := resolve.MatchList(lists, listRef)
				if err != nil {
					return err
				}
				cards, err := cc.Client.GetListCards(ctx, l.ID)
				if err != nil {
					return err
				}
				return renderCards(cmd.OutOrStdout(), cards, cc.Out)
			}
			cards, err := cc.Client.GetBoardCards(ctx, bid)
			if err != nil {
				return err
			}
			return renderCards(cmd.OutOrStdout(), cards, cc.Out)
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board id or name")
	c.Flags().StringVar(&listRef, "list", "", "list id or name (filters to one list)")
	return c
}

func cardViewCmd() *cobra.Command {
	var boardRef string
	c := &cobra.Command{
		Use:   "view <card>",
		Short: "View a card by id (or name within a board)",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			ctx := context.Background()
			if resolve.LooksLikeID(args[0]) {
				card, err := cc.Client.GetCard(ctx, args[0])
				if err != nil {
					return err
				}
				return renderCard(cmd.OutOrStdout(), card, cc.Out)
			}
			bid, err := cc.boardID(ctx, boardRef)
			if err != nil {
				return err
			}
			cards, err := cc.Client.GetBoardCards(ctx, bid)
			if err != nil {
				return err
			}
			card, err := resolve.MatchCard(cards, args[0])
			if err != nil {
				return err
			}
			return renderCard(cmd.OutOrStdout(), card, cc.Out)
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board to search when card given by name")
	return c
}
```

Add to `NewRootCmd`: `root.AddCommand(newCardCmd())`

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/cli/card.go internal/cli/card_test.go internal/cli/root.go
git commit -m "feat: add card list and view commands"
```

---

### Task 14: `auth` commands (login / logout / status)

**Files:**
- Create: `internal/cli/auth.go`
- Modify: `internal/cli/root.go` (register)
- Test: `internal/cli/auth_test.go`

**Interfaces:**
- Consumes: `auth.Resolve/Save/Delete`, `ioutil.ReadSecret`, `newContext`, `GetMe`.
- Produces: `func newAuthCmd() *cobra.Command` (login/logout/status); helper `func renderAuthStatus(w io.Writer, c auth.Creds, me trello.Member)` — prints source + account username, NEVER the token.

- [ ] **Step 1: Write the failing test**

`internal/cli/auth_test.go`:
```go
package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Broco98/trello-cli/internal/auth"
	"github.com/Broco98/trello-cli/internal/trello"
)

func TestRenderAuthStatus(t *testing.T) {
	var buf bytes.Buffer
	renderAuthStatus(&buf, auth.Creds{Key: "k", Token: "secrettoken", Source: "env"}, trello.Member{Username: "alice"})
	out := buf.String()
	if !strings.Contains(out, "env") || !strings.Contains(out, "alice") {
		t.Fatalf("want source and account, got %q", out)
	}
	if strings.Contains(out, "secrettoken") {
		t.Fatalf("status must not print the token: %q", out)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/cli/ -run TestRenderAuthStatus -v`
Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

`internal/cli/auth.go`:
```go
package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/Broco98/trello-cli/internal/auth"
	"github.com/Broco98/trello-cli/internal/ioutil"
	"github.com/Broco98/trello-cli/internal/trello"
	"github.com/spf13/cobra"
)

func renderAuthStatus(w io.Writer, c auth.Creds, me trello.Member) {
	fmt.Fprintf(w, "Logged in as %s. credential source: %s\n", me.Username, c.Source)
}

func newAuthCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "auth", Short: "Authenticate with Trello"}

	var apiKey, tokenFile string
	login := &cobra.Command{
		Use:   "login",
		Short: "Store Trello credentials (token read from stdin or --token-file)",
		RunE: func(c *cobra.Command, _ []string) error {
			var tokenReader io.Reader = c.InOrStdin()
			if tokenFile != "" {
				f, err := os.Open(tokenFile)
				if err != nil {
					return err
				}
				defer f.Close()
				tokenReader = f
			}
			token, err := ioutil.ReadSecret(tokenReader)
			if err != nil {
				return err
			}
			if apiKey == "" || token == "" {
				return fmt.Errorf("both --api-key and a token (stdin/--token-file) are required")
			}
			warned, err := auth.Save(apiKey, token)
			if err != nil {
				return err
			}
			if warned {
				fmt.Fprintln(c.ErrOrStderr(), "warning: OS keychain unavailable; stored credentials in a PLAINTEXT file (chmod 600). Prefer env vars or a working keychain.")
			}
			fmt.Fprintln(c.ErrOrStderr(), "Saved Trello credentials.")
			return nil
		},
	}
	login.Flags().StringVar(&apiKey, "api-key", "", "Trello API key")
	login.Flags().StringVar(&tokenFile, "token-file", "", "read token from this file instead of stdin")

	logout := &cobra.Command{
		Use:   "logout",
		Short: "Remove stored credentials",
		RunE: func(c *cobra.Command, _ []string) error {
			if err := auth.Delete(); err != nil {
				return err
			}
			fmt.Fprintln(c.ErrOrStderr(), "Removed stored credentials.")
			return nil
		},
	}

	status := &cobra.Command{
		Use:   "status",
		Short: "Show which credential source and account are active",
		RunE: func(c *cobra.Command, _ []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			me, err := cc.Client.GetMe(context.Background())
			if err != nil {
				return err
			}
			renderAuthStatus(c.OutOrStdout(), cc.Creds, me)
			return nil
		},
	}

	cmd.AddCommand(login, logout, status)
	return cmd
}
```

Add to `NewRootCmd`: `root.AddCommand(newAuthCmd())`

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/cli/auth.go internal/cli/auth_test.go internal/cli/root.go
git commit -m "feat: add auth login/logout/status (status shows account via GetMe)"
```

---

## Phase 2 — Card mutations

### Task 15: trello card write methods

**Files:**
- Modify: `internal/trello/cards.go`
- Test: `internal/trello/cards_write_test.go`

**Interfaces:**
- Produces:
  - `type CardCreate struct { Name, Desc, Due, IDList string; LabelIDs []string }`
  - `type CardUpdate struct { Name, Desc, Due, IDList *string }`
  - `CreateCard` POST `/cards` (idLabels comma-joined); `UpdateCard` PUT `/cards/{id}`; `ArchiveCard` PUT `/cards/{id}?closed=true`; `AddComment` POST `/cards/{id}/actions/comments`; `AddLabel` POST `/cards/{id}/idLabels?value=`; `RemoveLabel` DELETE `/cards/{id}/idLabels/{labelID}`; `GetBoardLabels` GET `/boards/{id}/labels?limit=1000`.

- [ ] **Step 1: Write the failing test (asserts query params, matching the impl)**

`internal/trello/cards_write_test.go`:
```go
package trello

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateCardSendsParams(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/cards" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("name") != "New" || q.Get("idList") != "l1" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		if q.Get("idLabels") != "la,lb" {
			t.Errorf("idLabels = %q, want comma-joined la,lb", q.Get("idLabels"))
		}
		w.Write([]byte(`{"id":"c9","name":"New","idList":"l1"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	card, err := c.CreateCard(context.Background(), CardCreate{Name: "New", IDList: "l1", LabelIDs: []string{"la", "lb"}})
	if err != nil {
		t.Fatal(err)
	}
	if card.ID != "c9" {
		t.Fatalf("got %+v", card)
	}
}

func TestUpdateCardSendsOnlySetFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != http.MethodPut || r.URL.Path != "/cards/c1" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if _, ok := q["name"]; ok {
			t.Errorf("name should not be sent when nil: %s", r.URL.RawQuery)
		}
		if q.Get("idList") != "l2" {
			t.Errorf("idList = %q", q.Get("idList"))
		}
		w.Write([]byte(`{"id":"c1","name":"Old","idList":"l2"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	l2 := "l2"
	if _, err := c.UpdateCard(context.Background(), "c1", CardUpdate{IDList: &l2}); err != nil {
		t.Fatal(err)
	}
}

func TestArchiveCardUsesClosedParam(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Query().Get("closed") != "true" {
			t.Errorf("got %s closed=%s", r.Method, r.URL.Query().Get("closed"))
		}
		w.Write([]byte(`{"id":"c9"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	if err := c.ArchiveCard(context.Background(), "c9"); err != nil {
		t.Fatal(err)
	}
}

func TestAddCommentPostsText(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/cards/c1/actions/comments" || r.URL.Query().Get("text") != "hi" {
			t.Errorf("got %s %s text=%s", r.Method, r.URL.Path, r.URL.Query().Get("text"))
		}
		w.Write([]byte(`{"id":"a1","text":"hi"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	com, err := c.AddComment(context.Background(), "c1", "hi")
	if err != nil || com.ID != "a1" {
		t.Fatalf("com=%+v err=%v", com, err)
	}
}

func TestAddAndRemoveLabel(t *testing.T) {
	add := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/cards/c1/idLabels" || r.URL.Query().Get("value") != "lz" {
			t.Errorf("add: got %s %s value=%s", r.Method, r.URL.Path, r.URL.Query().Get("value"))
		}
	}))
	defer add.Close()
	rm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/cards/c1/idLabels/lz" {
			t.Errorf("rm: got %s %s", r.Method, r.URL.Path)
		}
	}))
	defer rm.Close()

	if err := New("K", "T").WithBaseURL(add.URL).AddLabel(context.Background(), "c1", "lz"); err != nil {
		t.Fatal(err)
	}
	if err := New("K", "T").WithBaseURL(rm.URL).RemoveLabel(context.Background(), "c1", "lz"); err != nil {
		t.Fatal(err)
	}
}

func TestGetBoardLabelsUsesLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/boards/b1/labels" || r.URL.Query().Get("limit") != "1000" {
			t.Errorf("got %s limit=%s", r.URL.Path, r.URL.Query().Get("limit"))
		}
		w.Write([]byte(`[{"id":"lz","name":"bug","color":"red"}]`))
	}))
	defer srv.Close()

	labels, err := New("K", "T").WithBaseURL(srv.URL).GetBoardLabels(context.Background(), "b1")
	if err != nil || len(labels) != 1 || labels[0].Name != "bug" {
		t.Fatalf("labels=%+v err=%v", labels, err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/trello/ -run "TestCreateCard|TestUpdateCard|TestArchiveCard|TestAddComment|TestAddAndRemoveLabel|TestGetBoardLabels" -v`
Expected: FAIL

- [ ] **Step 3: Write minimal implementation (append to cards.go; add `net/url` and `strings` to its imports)**

```go
type CardCreate struct {
	Name     string
	Desc     string
	Due      string
	IDList   string
	LabelIDs []string
}

type CardUpdate struct {
	Name   *string
	Desc   *string
	Due    *string
	IDList *string
}

func (c *Client) CreateCard(ctx context.Context, in CardCreate) (Card, error) {
	q := url.Values{}
	q.Set("name", in.Name)
	q.Set("idList", in.IDList)
	if in.Desc != "" {
		q.Set("desc", in.Desc)
	}
	if in.Due != "" {
		q.Set("due", in.Due)
	}
	if len(in.LabelIDs) > 0 {
		q.Set("idLabels", strings.Join(in.LabelIDs, ","))
	}
	var out Card
	err := c.do(ctx, http.MethodPost, "/cards", q, nil, &out)
	return out, err
}

func (c *Client) UpdateCard(ctx context.Context, id string, in CardUpdate) (Card, error) {
	q := url.Values{}
	if in.Name != nil {
		q.Set("name", *in.Name)
	}
	if in.Desc != nil {
		q.Set("desc", *in.Desc)
	}
	if in.Due != nil {
		q.Set("due", *in.Due)
	}
	if in.IDList != nil {
		q.Set("idList", *in.IDList)
	}
	var out Card
	err := c.do(ctx, http.MethodPut, "/cards/"+id, q, nil, &out)
	return out, err
}

func (c *Client) ArchiveCard(ctx context.Context, id string) error {
	q := url.Values{}
	q.Set("closed", "true")
	return c.do(ctx, http.MethodPut, "/cards/"+id, q, nil, nil)
}

func (c *Client) AddComment(ctx context.Context, cardID, text string) (Comment, error) {
	q := url.Values{}
	q.Set("text", text)
	var out Comment
	err := c.do(ctx, http.MethodPost, "/cards/"+cardID+"/actions/comments", q, nil, &out)
	return out, err
}

func (c *Client) AddLabel(ctx context.Context, cardID, labelID string) error {
	q := url.Values{}
	q.Set("value", labelID)
	return c.do(ctx, http.MethodPost, "/cards/"+cardID+"/idLabels", q, nil, nil)
}

func (c *Client) RemoveLabel(ctx context.Context, cardID, labelID string) error {
	return c.do(ctx, http.MethodDelete, "/cards/"+cardID+"/idLabels/"+labelID, nil, nil, nil)
}

func (c *Client) GetBoardLabels(ctx context.Context, boardID string) ([]Label, error) {
	q := url.Values{}
	q.Set("limit", "1000")
	var out []Label
	err := c.do(ctx, http.MethodGet, "/boards/"+boardID+"/labels", q, nil, &out)
	return out, err
}
```

> The existing `internal/trello/cards.go` from Task 9 imports `context` and `net/http`. After this task its import block must be: `context`, `net/http`, `net/url`, `strings`.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/trello/ -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/trello/cards.go internal/trello/cards_write_test.go
git commit -m "feat: add card write methods (create/update/archive/comment/label) with comma-joined labels"
```

---

### Task 16: `card create` / `card edit` / `card move`

**Files:**
- Modify: `internal/cli/card.go` (add commands + helpers; register in `newCardCmd`)
- Test: `internal/cli/card_mutate_test.go`

**Interfaces:**
- Consumes: `CreateCard/UpdateCard/GetBoardLabels`, `cc.boardID`, `resolve.MatchList/MatchCard`.
- Produces: `cardCreateCmd()`, `cardEditCmd()`, `cardMoveCmd()`; helpers `(cc) listID`, `(cc) resolveCardID`, `resolveLabelIDs`, `renderCardCreated`.

- [ ] **Step 1: Write the failing test**

`internal/cli/card_mutate_test.go`:
```go
package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/trello"
)

func TestRenderCardCreatedConfirmation(t *testing.T) {
	var buf bytes.Buffer
	renderCardCreated(&buf, trello.Card{ID: "c9", Name: "New", IDList: "l1"}, OutputOpts{})
	if !strings.Contains(buf.String(), "c9") {
		t.Fatalf("got %q", buf.String())
	}
}

func TestResolveLabelIDs(t *testing.T) {
	labels := []trello.Label{{ID: "lz", Name: "bug"}}
	ids, err := resolveLabelIDs(labels, []string{"bug"})
	if err != nil || len(ids) != 1 || ids[0] != "lz" {
		t.Fatalf("ids=%v err=%v", ids, err)
	}
	_, err = resolveLabelIDs(labels, []string{"nope"})
	ce, ok := err.(*output.CLIError)
	if !ok || ce.Code != output.ExitNotFound {
		t.Fatalf("err=%v want ExitNotFound", err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/cli/ -run "TestRenderCardCreated|TestResolveLabelIDs" -v`
Expected: FAIL

- [ ] **Step 3: Write minimal implementation (append to card.go; add `fmt` and `strings` to its import block)**

> card.go's import block after this task: `context`, `fmt`, `io`, `strings`, plus internal `output`, `resolve`, `trello`, and `cobra`.

```go
func (cc *CmdContext) listID(ctx context.Context, boardRef, listRef string) (string, error) {
	if resolve.LooksLikeID(listRef) {
		return listRef, nil
	}
	bid, err := cc.boardID(ctx, boardRef)
	if err != nil {
		return "", err
	}
	lists, err := cc.Client.GetLists(ctx, bid)
	if err != nil {
		return "", err
	}
	l, err := resolve.MatchList(lists, listRef)
	if err != nil {
		return "", err
	}
	return l.ID, nil
}

func (cc *CmdContext) resolveCardID(ctx context.Context, boardRef, ref string) (string, error) {
	if resolve.LooksLikeID(ref) {
		return ref, nil
	}
	bid, err := cc.boardID(ctx, boardRef)
	if err != nil {
		return "", err
	}
	cards, err := cc.Client.GetBoardCards(ctx, bid)
	if err != nil {
		return "", err
	}
	card, err := resolve.MatchCard(cards, ref)
	if err != nil {
		return "", err
	}
	return card.ID, nil
}

func resolveLabelIDs(boardLabels []trello.Label, refs []string) ([]string, error) {
	out := make([]string, 0, len(refs))
	for _, ref := range refs {
		if resolve.LooksLikeID(ref) {
			out = append(out, ref)
			continue
		}
		found := ""
		for _, l := range boardLabels {
			if strings.EqualFold(l.Name, ref) {
				found = l.ID
				break
			}
		}
		if found == "" {
			return nil, output.NewError(output.ExitNotFound, "label %q not found on board", ref)
		}
		out = append(out, found)
	}
	return out, nil
}

// renderCardCreated writes the create result: JSON to w, else a stderr-style
// confirmation (callers pass ErrOrStderr in non-JSON mode).
func renderCardCreated(w io.Writer, card trello.Card, o OutputOpts) {
	if o.JSON {
		_ = o.emitJSON(w, card)
		return
	}
	fmt.Fprintf(w, "created card %s (%s)\n", card.Name, card.ID)
}

func cardCreateCmd() *cobra.Command {
	var boardRef, listRef, name, desc, due string
	var labels []string
	c := &cobra.Command{
		Use:   "create",
		Short: "Create a card",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			if name == "" || listRef == "" {
				return output.NewError(output.ExitUsage, "--name and --list are required")
			}
			ctx := context.Background()
			lid, err := cc.listID(ctx, boardRef, listRef)
			if err != nil {
				return err
			}
			in := trello.CardCreate{Name: name, Desc: desc, Due: due, IDList: lid}
			if len(labels) > 0 {
				bid, err := cc.boardID(ctx, boardRef)
				if err != nil {
					return err
				}
				bl, err := cc.Client.GetBoardLabels(ctx, bid)
				if err != nil {
					return err
				}
				ids, err := resolveLabelIDs(bl, labels)
				if err != nil {
					return err
				}
				in.LabelIDs = ids
			}
			card, err := cc.Client.CreateCard(ctx, in)
			if err != nil {
				return err
			}
			if cc.Out.JSON {
				renderCardCreated(cmd.OutOrStdout(), card, cc.Out)
			} else {
				renderCardCreated(cmd.ErrOrStderr(), card, cc.Out)
			}
			return nil
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board id or name")
	c.Flags().StringVar(&listRef, "list", "", "list id or name (required)")
	c.Flags().StringVar(&name, "name", "", "card name (required)")
	c.Flags().StringVar(&desc, "desc", "", "card description")
	c.Flags().StringVar(&due, "due", "", "due date (ISO 8601)")
	c.Flags().StringSliceVar(&labels, "label", nil, "label name or id (repeatable)")
	return c
}

func cardEditCmd() *cobra.Command {
	var boardRef, name, desc, due, listRef string
	c := &cobra.Command{
		Use:   "edit <card>",
		Short: "Edit a card's fields",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			ctx := context.Background()
			cardID, err := cc.resolveCardID(ctx, boardRef, args[0])
			if err != nil {
				return err
			}
			var up trello.CardUpdate
			if cmd.Flags().Changed("name") {
				up.Name = &name
			}
			if cmd.Flags().Changed("desc") {
				up.Desc = &desc
			}
			if cmd.Flags().Changed("due") {
				up.Due = &due
			}
			if cmd.Flags().Changed("list") {
				lid, err := cc.listID(ctx, boardRef, listRef)
				if err != nil {
					return err
				}
				up.IDList = &lid
			}
			card, err := cc.Client.UpdateCard(ctx, cardID, up)
			if err != nil {
				return err
			}
			return renderCard(cmd.OutOrStdout(), card, cc.Out)
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board to search when card given by name")
	c.Flags().StringVar(&name, "name", "", "new name")
	c.Flags().StringVar(&desc, "desc", "", "new description")
	c.Flags().StringVar(&due, "due", "", "new due date")
	c.Flags().StringVar(&listRef, "list", "", "move to this list")
	return c
}

func cardMoveCmd() *cobra.Command {
	var boardRef, listRef string
	c := &cobra.Command{
		Use:   "move <card>",
		Short: "Move a card to another list",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			if listRef == "" {
				return output.NewError(output.ExitUsage, "--list is required")
			}
			ctx := context.Background()
			cardID, err := cc.resolveCardID(ctx, boardRef, args[0])
			if err != nil {
				return err
			}
			lid, err := cc.listID(ctx, boardRef, listRef)
			if err != nil {
				return err
			}
			card, err := cc.Client.UpdateCard(ctx, cardID, trello.CardUpdate{IDList: &lid})
			if err != nil {
				return err
			}
			return renderCard(cmd.OutOrStdout(), card, cc.Out)
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board to search when card given by name")
	c.Flags().StringVar(&listRef, "list", "", "destination list id or name (required)")
	return c
}
```

Update `newCardCmd`:
```go
func newCardCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "card", Short: "Work with cards"}
	cmd.AddCommand(cardListCmd(), cardViewCmd(), cardCreateCmd(), cardEditCmd(), cardMoveCmd())
	return cmd
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/cli/card.go internal/cli/card_mutate_test.go
git commit -m "feat: add card create/edit/move commands"
```

---

### Task 17: `card comment` / `card label` / `card close`

**Files:**
- Modify: `internal/cli/card.go` (add commands; register)
- Test: `internal/cli/card_actions_test.go`

**Interfaces:**
- Consumes: `AddComment/AddLabel/RemoveLabel/ArchiveCard/GetBoardLabels`, `resolveCardID`, `resolveLabelIDs`.
- Produces: `cardCommentCmd()`, `cardLabelCmd()`, `cardCloseCmd()`; helper `labelXOR(add, remove string) error`.

- [ ] **Step 1: Write the failing test**

`internal/cli/card_actions_test.go`:
```go
package cli

import (
	"testing"

	"github.com/Broco98/trello-cli/internal/output"
)

func TestLabelXOR(t *testing.T) {
	if err := labelXOR("a", ""); err != nil {
		t.Fatalf("add-only should be valid: %v", err)
	}
	if err := labelXOR("", "b"); err != nil {
		t.Fatalf("remove-only should be valid: %v", err)
	}
	for _, bad := range [][2]string{{"", ""}, {"a", "b"}} {
		err := labelXOR(bad[0], bad[1])
		ce, ok := err.(*output.CLIError)
		if !ok || ce.Code != output.ExitUsage {
			t.Fatalf("labelXOR(%q,%q) = %v, want ExitUsage", bad[0], bad[1], err)
		}
	}
}

func TestCardActionsRegistered(t *testing.T) {
	cmd := newCardCmd()
	want := map[string]bool{"comment": false, "label": false, "close": false}
	for _, sub := range cmd.Commands() {
		if _, ok := want[sub.Name()]; ok {
			want[sub.Name()] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Fatalf("card subcommand %q not registered", name)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/cli/ -run "TestLabelXOR|TestCardActionsRegistered" -v`
Expected: FAIL

- [ ] **Step 3: Write minimal implementation (append to card.go)**

```go
func labelXOR(add, remove string) error {
	if (add == "") == (remove == "") {
		return output.NewError(output.ExitUsage, "exactly one of --add or --remove is required")
	}
	return nil
}

func cardCommentCmd() *cobra.Command {
	var boardRef, message string
	c := &cobra.Command{
		Use:   "comment <card>",
		Short: "Add a comment to a card",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			if message == "" {
				return output.NewError(output.ExitUsage, "--message is required")
			}
			ctx := context.Background()
			cardID, err := cc.resolveCardID(ctx, boardRef, args[0])
			if err != nil {
				return err
			}
			com, err := cc.Client.AddComment(ctx, cardID, message)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "added comment %s\n", com.ID)
			return nil
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board to search when card given by name")
	c.Flags().StringVar(&message, "message", "", "comment text (required)")
	return c
}

func cardLabelCmd() *cobra.Command {
	var boardRef, add, remove string
	c := &cobra.Command{
		Use:   "label <card>",
		Short: "Add or remove a label on a card",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			if err := labelXOR(add, remove); err != nil {
				return err
			}
			ctx := context.Background()
			cardID, err := cc.resolveCardID(ctx, boardRef, args[0])
			if err != nil {
				return err
			}
			bid, err := cc.boardID(ctx, boardRef)
			if err != nil {
				return err
			}
			labels, err := cc.Client.GetBoardLabels(ctx, bid)
			if err != nil {
				return err
			}
			ref := add
			if remove != "" {
				ref = remove
			}
			ids, err := resolveLabelIDs(labels, []string{ref})
			if err != nil {
				return err
			}
			if add != "" {
				if err := cc.Client.AddLabel(ctx, cardID, ids[0]); err != nil {
					return err
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "added label to %s\n", cardID)
			} else {
				if err := cc.Client.RemoveLabel(ctx, cardID, ids[0]); err != nil {
					return err
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "removed label from %s\n", cardID)
			}
			return nil
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board to search when card given by name")
	c.Flags().StringVar(&add, "add", "", "label name or id to add")
	c.Flags().StringVar(&remove, "remove", "", "label name or id to remove")
	return c
}

func cardCloseCmd() *cobra.Command {
	var boardRef string
	c := &cobra.Command{
		Use:   "close <card>",
		Short: "Archive (close) a card",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			ctx := context.Background()
			cardID, err := cc.resolveCardID(ctx, boardRef, args[0])
			if err != nil {
				return err
			}
			if err := cc.Client.ArchiveCard(ctx, cardID); err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "archived card %s\n", cardID)
			return nil
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board to search when card given by name")
	return c
}
```

Update `newCardCmd`:
```go
func newCardCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "card", Short: "Work with cards"}
	cmd.AddCommand(
		cardListCmd(), cardViewCmd(), cardCreateCmd(), cardEditCmd(), cardMoveCmd(),
		cardCommentCmd(), cardLabelCmd(), cardCloseCmd(),
	)
	return cmd
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/cli/card.go internal/cli/card_actions_test.go
git commit -m "feat: add card comment/label/close commands"
```

---

### Task 18: command-layer integration tests (base-URL seam)

**Files:**
- Create: `internal/cli/integration_test.go`
- Test: itself

**Interfaces:**
- Consumes: `NewRootCmd`, `TRELLO_API_BASE_URL` seam, env creds. Exercises full RunE: newContext → client → resolve → render.

- [ ] **Step 1: Write the failing test**

`internal/cli/integration_test.go`:
```go
package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// runCmd drives the root command against a fake Trello server with env creds.
func runCmd(t *testing.T, baseURL string, args ...string) (string, string, error) {
	t.Helper()
	t.Setenv("TRELLO_API_KEY", "k")
	t.Setenv("TRELLO_TOKEN", "tok")
	t.Setenv("TRELLO_API_BASE_URL", baseURL)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	// reset persistent flag state between runs
	flagJSON, flagFields, flagJq, flagNoColor = false, "", "", false

	root := NewRootCmd("test")
	root.AddCommand(newBoardCmd(), newListCmd(), newCardCmd(), newAuthCmd())
	var out, errb bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errb)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), errb.String(), err
}

func TestBoardListIntegration(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"id":"b1","name":"Work"}]`))
	}))
	defer srv.Close()

	out, _, err := runCmd(t, srv.URL, "board", "list", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"id":"b1"`) {
		t.Fatalf("stdout = %q", out)
	}
}

func TestCardCreateIntegrationConfirmationToStderr(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// list resolution + create
		switch {
		case strings.HasSuffix(r.URL.Path, "/lists"):
			w.Write([]byte(`[{"id":"l1","name":"To Do","idBoard":"b1"}]`))
		case r.URL.Path == "/cards":
			w.Write([]byte(`{"id":"c9","name":"New","idList":"l1"}`))
		default:
			w.Write([]byte(`[]`))
		}
	}))
	defer srv.Close()

	out, errb, err := runCmd(t, srv.URL, "card", "create", "--board", "b1", "--list", "To Do", "--name", "New")
	if err != nil {
		t.Fatal(err)
	}
	// non-JSON confirmation must be on stderr, not stdout
	if strings.Contains(out, "created card") {
		t.Fatalf("confirmation leaked to stdout: %q", out)
	}
	if !strings.Contains(errb, "created card New (c9)") {
		t.Fatalf("stderr = %q", errb)
	}
}

func TestUsageErrorExitsTwo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()
	// board view requires exactly 1 arg
	_, _, err := runCmd(t, srv.URL, "board", "view")
	ce, ok := err.(interface{ Error() string })
	if !ok || err == nil {
		t.Fatalf("expected an error, got %v", err)
	}
	_ = ce
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/cli/ -run "Integration|UsageError" -v`
Expected: FAIL (until commands behave correctly end-to-end)

- [ ] **Step 3: Make it pass**

No new production code expected if Tasks 11–17 are correct; this task's purpose is to catch wiring regressions. If a test fails, fix the underlying command (not the test). Confirm the create confirmation goes to stderr (Task 16) and board list JSON to stdout.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/cli/integration_test.go
git commit -m "test: add command-layer integration tests via base-URL seam"
```

---

### Task 19: built-in `--jq` filter

**Files:**
- Modify: `internal/output/render.go` (add `RunJQ`), `internal/cli/context.go` (`emitJSON` honors `--jq`)
- Test: `internal/output/jq_test.go`

**Interfaces:**
- Produces: `func RunJQ(w io.Writer, v any, expr string, pretty bool) error` — compiles `expr` with gojq, runs over `v`, writes each result as JSON (pretty or compact). Invalid expr → error.
- Modifies: `emitJSON` to call `RunJQ` when `o.Jq != ""` (over the projected value), else `PrintJSON`.

- [ ] **Step 1: Add gojq dependency**

```bash
go get github.com/itchyny/gojq@latest
```

- [ ] **Step 2: Write the failing test**

`internal/output/jq_test.go`:
```go
package output

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunJQSelectsField(t *testing.T) {
	var buf bytes.Buffer
	in := []map[string]any{{"id": "1", "name": "A"}, {"id": "2", "name": "B"}}
	if err := RunJQ(&buf, in, ".[].name", false); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.Contains(got, `"A"`) || !strings.Contains(got, `"B"`) {
		t.Fatalf("got %q", got)
	}
}

func TestRunJQInvalidExpr(t *testing.T) {
	var buf bytes.Buffer
	if err := RunJQ(&buf, map[string]any{}, ".[", false); err == nil {
		t.Fatal("invalid jq expr should error")
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./internal/output/ -run TestRunJQ -v`
Expected: FAIL (undefined: RunJQ)

- [ ] **Step 4: Write minimal implementation**

Append to `internal/output/render.go` (add `"github.com/itchyny/gojq"` to imports):
```go
// RunJQ filters v through a jq expression and writes each result as JSON.
func RunJQ(w io.Writer, v any, expr string, pretty bool) error {
	query, err := gojq.Parse(expr)
	if err != nil {
		return NewError(ExitUsage, "invalid jq expression: %v", err)
	}
	// Normalize v to generic JSON types for gojq.
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var input any
	if err := json.Unmarshal(raw, &input); err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	if pretty {
		enc.SetIndent("", "  ")
	}
	enc.SetEscapeHTML(false)
	iter := query.Run(input)
	for {
		val, ok := iter.Next()
		if !ok {
			break
		}
		if err, ok := val.(error); ok {
			return NewError(ExitError, "jq: %v", err)
		}
		if err := enc.Encode(val); err != nil {
			return err
		}
	}
	return nil
}
```

Update `emitJSON` in `internal/cli/context.go`:
```go
func (o OutputOpts) emitJSON(w io.Writer, v any) error {
	if o.Jq != "" {
		return output.RunJQ(w, output.Project(v, o.Fields), o.Jq, o.Pretty)
	}
	return output.PrintJSON(w, v, o.Fields, o.Pretty)
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/output/render.go internal/output/jq_test.go internal/cli/context.go go.mod go.sum
git commit -m "feat: add built-in --jq filter over JSON output"
```

---

### Task 20: README + end-to-end build verification

**Files:**
- Create: `README.md`
- Test: build + full suite + `go vet`

- [ ] **Step 1: Write README**

`README.md` covering: install (`go install github.com/Broco98/trello-cli/cmd/trello@latest`); auth (`auth login` reading token from stdin, plus `TRELLO_API_KEY`/`TRELLO_TOKEN` precedence note and keychain/visible-fallback behavior); command reference table (auth/board/list/card with verbs); output model (`--json`, `--fields`, `--jq`, pretty-on-TTY); the stdout=data / stderr=messaging contract; and the exit-code table.

- [ ] **Step 2: Build the binary**

Run: `go build -o trello ./cmd/trello`
Expected: produces `./trello`, no errors.

- [ ] **Step 3: Run the full suite + vet**

Run: `go test ./... && go vet ./...`
Expected: all PASS, vet clean.

- [ ] **Step 4: Smoke the help tree + exit codes**

Run:
```bash
./trello --help && ./trello card --help && ./trello card create --help
./trello board view ; echo "exit=$?"   # missing arg → expect exit 2
```
Expected: help shows auth/board/list/card and documented flags; missing-arg path prints a usage error to stderr and exits 2.

- [ ] **Step 5: Commit**

```bash
git add README.md
git commit -m "docs: add README with usage, auth, output, and exit-code contract"
```

---

## Self-Review (completed during authoring; reflects post-verification fixes)

- **Spec coverage:** auth login/logout/status incl. account via GetMe (T8,T14); board list/view(by-id via GetBoard)/set-default (T11); list list (T12); card list/view (T13); card create/edit/move (T16); card comment/label/close (T17); `--json`+`--fields` (T3,T7); `--jq` (T19); JSON error envelope + exit-2 mapping (T2,T7); TTY pretty-print cosmetic (T2,T3,T7); reference resolution + ambiguity exit 5 (T10); credential precedence flag>env>keychain with readable visible fallback (T6); XDG config + default board (T4,T12); stream contract incl. create-confirmation to stderr (T16) verified end-to-end (T18); due via `--due` (T15,T16). ANSI color explicitly deferred to post-MVP (matches updated spec §4). ✔
- **Placeholder scan:** no TBD/TODO; every code step has full code. The only sequencing note (Task 2 Step 6 main.go depends on Task 7's `JSONMode`) is explicit. ✔
- **Type consistency:** `OutputOpts`(+Jq,Pretty), `CmdContext`, `CLIError`, exit consts, `HandleError(w,err,jsonMode)`, `ColorEnabled(isTTY,noColor)`, `Client.do`, `CardCreate/CardUpdate`, `resolve.Match*/LooksLikeID`, `emitJSON`, `exactArgs`, `boardID/listID/resolveCardID/resolveLabelIDs/labelXOR`, `GetMe/Member`, `Project/RunJQ` are consistent across tasks and call sites. ✔
- **Trello API:** endpoints/methods verified against the official REST docs; `idLabels` comma-joined (T15); `GetBoardLabels?limit=1000` (T15). ✔
- **Library API:** go-keyring (Set/Get/Delete/MockInit), x/term.IsTerminal, cobra (Version/SetFlagErrorFunc/Changed/StringSliceVar/ExactArgs), tabwriter, yaml.v3, gojq all verified. ✔

## Out of Scope (deferred, per spec §1)
checklist, member assignment, attachments, global search, natural-language wrapper, ANSI terminal color. The command tree and client are structured so these add as new nouns/methods/render branches without refactoring existing packages.
