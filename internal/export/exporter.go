// Package export provides formatters for exporting conversations.
package export

import (
	"fmt"
	"io"

	"github.com/morganhein/ccexport/internal/conversation"
)

// Exporter formats a conversation and writes it to the given writer.
type Exporter interface {
	Export(conv *conversation.Conversation, w io.Writer) error
}

// ForFormat returns the appropriate exporter for the given format name.
func ForFormat(format string) (Exporter, error) {
	switch format {
	case "json":
		return &JSONExporter{}, nil
	case "markdown", "md":
		return &MarkdownExporter{}, nil
	default:
		return nil, fmt.Errorf("unknown format: %q (supported: json, markdown)", format)
	}
}
