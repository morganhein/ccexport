package export

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/morganhein/ccexport/internal/conversation"
)

// JSONExporter writes conversations as indented JSON.
type JSONExporter struct{}

func (e *JSONExporter) Export(conv *conversation.Conversation, w io.Writer) error {
	data, err := json.MarshalIndent(conv, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}

	_, err = w.Write(data)
	if err != nil {
		return fmt.Errorf("write json: %w", err)
	}

	_, err = w.Write([]byte("\n"))
	return err
}
