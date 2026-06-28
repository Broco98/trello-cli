package output

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/itchyny/gojq"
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
