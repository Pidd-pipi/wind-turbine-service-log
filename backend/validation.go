package main

import "fmt"

func validateLogStatus(s string) error {
	switch s {
	case "reported", "assigned", "completed":
		return nil
	default:
		return fmt.Errorf("status must be reported, assigned, or completed")
	}
}
