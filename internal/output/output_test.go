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
