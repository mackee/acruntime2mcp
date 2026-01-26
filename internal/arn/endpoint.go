package arn

import (
	"fmt"
	"regexp"
	"strings"
)

var endpointNamePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]{0,47}$`)

// ExtractEndpointName extracts the endpoint name from a runtime endpoint ARN.
func ExtractEndpointName(endpointARN string) (string, error) {
	if endpointARN == "" {
		return "", fmt.Errorf("endpoint ARN is empty")
	}

	name := extractSegment(endpointARN, "/runtime-endpoint/")
	if endpointNamePattern.MatchString(name) {
		return name, nil
	}
	return "", fmt.Errorf("unable to extract endpoint name from ARN: %s", endpointARN)
}

// ExtractRuntimeARN extracts the runtime ARN from a runtime endpoint ARN.
func ExtractRuntimeARN(endpointARN string) (string, error) {
	if endpointARN == "" {
		return "", fmt.Errorf("endpoint ARN is empty")
	}

	if idx := strings.Index(endpointARN, "/runtime-endpoint/"); idx >= 0 {
		return endpointARN[:idx], nil
	}
	return "", fmt.Errorf("unable to extract runtime ARN from endpoint ARN: %s", endpointARN)
}

func extractSegment(s, marker string) string {
	idx := strings.Index(s, marker)
	if idx < 0 {
		return ""
	}
	start := idx + len(marker)
	if start >= len(s) {
		return ""
	}
	seg := s[start:]
	if next := strings.Index(seg, "/"); next >= 0 {
		seg = seg[:next]
	}
	return seg
}
