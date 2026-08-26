package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// opsParseRecordLine parses one exported line into a record.
func opsParseRecordLine(line string) (OpsRecord, error) {
	parts := strings.Split(line, "|")
	if len(parts) != 6 {
		return OpsRecord{}, fmt.Errorf("%w: import line malformed", ErrOpsInvalid)
	}
	record := OpsRecord{
		ID:        parts[0],
		Subject:   parts[1],
		Status:    OpsStatus(parts[2]),
		Priority:  OpsPriority(parts[3]),
		Owner:     parts[4],
		UpdatedAt: parts[5],
		Labels:    map[string]string{},
	}
	return record, nil
}

// opsImportRecords reads exported lines from r.
func opsImportRecords(r io.Reader) ([]OpsRecord, error) {
	scanner := bufio.NewScanner(r)
	var records []OpsRecord
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		record, err := opsParseRecordLine(line)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

// opsImportFromFile reads records from the file at path.
func opsImportFromFile(path string) ([]OpsRecord, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return opsImportRecords(file)
}


type opsReadOpener func(path string) (io.ReadCloser, error)

// opsImportFromFileWith reads records from path using the provided opener.
func opsImportFromFileWith(opener opsReadOpener, path string) ([]OpsRecord, error) {
	file, err := opener(path)
	if err != nil {
		return nil, err
	}
	records, err := opsImportRecords(file)
	if err != nil {
		return nil, err
	}
	return records, nil
}
