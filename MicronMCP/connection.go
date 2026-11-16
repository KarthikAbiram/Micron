package main

import (
	"fmt"
	"strings"
	"time"
)

const connectionRetryInterval = 100 * time.Millisecond

func waitForGRPCAddress(network, serviceID string, timeout time.Duration, query func(string, string) (string, error)) (string, error) {
	network = strings.ToLower(strings.TrimSpace(network))
	serviceID = strings.ToLower(strings.TrimSpace(serviceID))
	if network == "" {
		return "", fmt.Errorf("network must be set")
	}
	if serviceID == "" {
		return "", fmt.Errorf("service ID must be set")
	}
	if timeout < 0 {
		return "", fmt.Errorf("timeout cannot be negative")
	}
	if query == nil {
		return "", fmt.Errorf("connection query must be provided")
	}

	deadline := time.Now().Add(timeout)
	var lastErr error
	for {
		address, err := query(network, serviceID)
		if err == nil && strings.TrimSpace(address) != "" {
			return strings.TrimSpace(address), nil
		}
		if err != nil {
			lastErr = err
		}

		wait := time.Until(deadline)
		if wait <= 0 {
			break
		}
		if wait > connectionRetryInterval {
			wait = connectionRetryInterval
		}
		time.Sleep(wait)
	}

	if lastErr != nil {
		return "", fmt.Errorf("timed out waiting for micronCLI connection address for network %q service %q after %s: %w", network, serviceID, timeout, lastErr)
	}
	return "", fmt.Errorf("timed out waiting for micronCLI connection address for network %q service %q after %s", network, serviceID, timeout)
}
