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
