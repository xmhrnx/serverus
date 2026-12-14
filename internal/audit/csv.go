package audit

import (
	"encoding/csv"
	"io"
	"time"
)

// WriteCSV writes entries as CSV, for a spreadsheet or an auditor.
func WriteCSV(w io.Writer, entries []Entry) error {
	c := csv.NewWriter(w)
	if err := c.Write([]string{"time", "server", "action", "detail", "result", "error"}); err != nil {
		return err
	}
	for _, e := range entries {
		result := "ok"
		if !e.OK() {
			result = "failed"
		}
		if err := c.Write([]string{e.Time.Format(time.RFC3339), e.Server, e.Action, e.Detail, result, e.Error}); err != nil {
			return err
		}
	}
	c.Flush()
	return c.Error()
}
