// Package out holds output helpers shared by every gorail command.
package out

import (
	"encoding/json"
	"fmt"
	"io"
)

// Exit codes shared by all commands.
const (
	ExitOK       = 0
	ExitBlocking = 2
)

// JSON writes v as indented JSON.
func JSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	return nil
}
