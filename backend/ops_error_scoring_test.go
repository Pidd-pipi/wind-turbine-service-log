package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOpsCodeSentinelWrapped(t *testing.T) {
	err := fmt.Errorf("lookup failed: %w", ErrOpsNotFound)
	if got := opsCode(err); got != "not_found" {
		t.Fatalf("wrapped sentinel misclassified: %q", got)
	}
	err2 := fmt.Errorf("update failed: %w", ErrOpsConflict)
	if got := opsCode(err2); got != "conflict" {
		t.Fatalf("wrapped conflict misclassified: %q", got)
	}
	err3 := wrapOps("store.get", "lookup", ErrOpsNotFound)
	if got := opsCode(err3); got != "not_found" {
		t.Fatalf("OpsError-wrapped sentinel misclassified: %q", got)
	}
}

func TestOpsErrorMessageKeepsCause(t *testing.T) {
	err := wrapOps("store.update", "persist", ErrOpsConflict)
	msg := err.Error()
	if !errors.Is(err, ErrOpsConflict) {
		t.Fatalf("error chain broken: %v", err)
	}
	if !contains(msg, "operations revision conflict") {
		t.Fatalf("error message dropped the cause: %q", msg)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestOpsRetryNonTransientNoRetry(t *testing.T) {
	ctx := context.Background()
	attempts := 0
	err := opsRunWithRetry(ctx, 5, func(context.Context) error {
		attempts++
		return ErrOpsNotFound
	})
	if err == nil || attempts != 1 {
		t.Fatalf("not-found was retried: attempts=%d err=%v", attempts, err)
	}
	attempts = 0
	err = opsRunWithRetry(ctx, 5, func(context.Context) error {
		attempts++
		return ErrOpsConflict
	})
	if err == nil || attempts != 1 {
		t.Fatalf("conflict was retried: attempts=%d err=%v", attempts, err)
	}
	attempts = 0
	err = opsRunWithRetry(ctx, 5, func(context.Context) error {
		attempts++
		if attempts < 3 {
			return errors.New("temporary upstream failure")
		}
		return nil
	})
	if err != nil || attempts != 3 {
		t.Fatalf("transient retry broken: attempts=%d err=%v", attempts, err)
	}
}

func TestOpsWriteErrorStatusMapping(t *testing.T) {
	rec := httptest.NewRecorder()
	opsWriteError(rec, ErrOpsNotFound)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("not-found status: got %d want 404", rec.Code)
	}
	rec = httptest.NewRecorder()
	opsWriteError(rec, ErrOpsTransition)
	if rec.Code < 400 || rec.Code >= 500 {
		t.Fatalf("transition must map to a 4xx client error, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	opsWriteError(rec, ErrOpsPolicy)
	if rec.Code < 400 || rec.Code >= 500 {
		t.Fatalf("policy must map to a 4xx client error, got %d", rec.Code)
	}
}
