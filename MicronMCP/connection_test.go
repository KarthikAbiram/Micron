package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestWaitForGRPCAddressRetriesUntilAvailable(t *testing.T) {
	calls := 0
	address, err := waitForGRPCAddress("MyNetwork", "MyService", time.Second, func(network, serviceID string) (string, error) {
		calls++
		if network != "mynetwork" || serviceID != "myservice" {
			t.Fatalf("query arguments = %q/%q, want lowercase values", network, serviceID)
		}
		if calls < 3 {
			return "", nil
		}
		return "localhost:50051", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if address != "localhost:50051" {
		t.Fatalf("address = %q, want localhost:50051", address)
	}
	if calls != 3 {
		t.Fatalf("query calls = %d, want 3", calls)
	}
}

func TestWaitForGRPCAddressReportsLastQueryErrorAtTimeout(t *testing.T) {
	wantErr := errors.New("service is not registered")
	start := time.Now()
	_, err := waitForGRPCAddress("network", "service", 20*time.Millisecond, func(string, string) (string, error) {
		return "", wantErr
	})
	if err == nil || !strings.Contains(err.Error(), wantErr.Error()) {
		t.Fatalf("error = %v, want timeout including last query error", err)
	}
	if time.Since(start) < 20*time.Millisecond {
		t.Fatal("returned before the configured timeout")
	}
}
