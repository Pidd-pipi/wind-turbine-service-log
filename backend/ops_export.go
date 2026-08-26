package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// opsFormatRecord renders one record as an exported line.
func opsFormatRecord(record OpsRecord) string {
	return strings.Join([]string{
		record.ID,
		record.Subject,
		string(record.Status),
		string(record.Priority),
		record.Owner,
		record.UpdatedAt,
	}, "|")
}

// opsExportRecords writes every record as a line to w.
func opsExportRecords(w io.Writer, records []OpsRecord) error {
	for _, record := range records {
		if _, err := fmt.Fprintln(w, opsFormatRecord(record)); err != nil {
			return fmt.Errorf("%w: export write", ErrOpsInvalid)
		}
	}
	return nil
}

// opsExportToFile writes records to the file at path and returns the count.
func opsExportToFile(path string, records []OpsRecord) (int, error) {
	file, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	if err := opsExportRecords(file, records); err != nil {
		return 0, err
	}
	return len(records), nil
}
