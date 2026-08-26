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


type opsFileOpener func(path string) (io.WriteCloser, error)

// opsExportToFileWith writes records to path using the provided opener.
func opsExportToFileWith(opener opsFileOpener, path string, records []OpsRecord) (count int, err error) {
	file, ferr := opener(path)
	if ferr != nil {
		return 0, ferr
	}
	defer func() {
		err = file.Close()
	}()
	if werr := opsExportRecords(file, records); werr != nil {
		return 0, werr
	}
	return len(records), nil
}

// opsExportBatchWith writes each group to its own file. Files are closed by a
// deferred call inside the loop.
func opsExportBatchWith(opener opsFileOpener, prefix string, groups map[string][]OpsRecord) (count int, err error) {
	for name, records := range groups {
		path := prefix + "-" + name + ".log"
		file, ferr := opener(path)
		if ferr != nil {
			return count, ferr
		}
		defer file.Close()
		if werr := opsExportRecords(file, records); werr != nil {
			return count, werr
		}
		count += len(records)
	}
	return count, nil
}
