// +build ignore

package main

import (
	"fmt"
	"regexp"
	"strings"
)

func testPathToRegex() {
	testCases := []string{
		"/users",
		"/users/{id}",
		"/api/v1/users/{userId}/orders/{orderId}",
		"/users/{id}/profile",
	}

	for _, path := range testCases {
		pattern := pathToRegexTest(path)
		fmt.Printf("Path: %s\n", path)
		fmt.Printf("Regex: %s\n", pattern.String())
		fmt.Println()
	}

	testMatches := []struct {
		path     string
		testURL  string
		expected bool
	}{
		{"/users/{id}", "/users/123", true},
		{"/users/{id}", "/users/abc", true},
		{"/users/{id}", "/users", false},
		{"/users", "/users", true},
		{"/users", "/users/123", false},
		{"/api/v1/users/{userId}/orders/{orderId}", "/api/v1/users/u123/orders/o456", true},
	}

	fmt.Println("=== Testing Matches ===")
	for _, tc := range testMatches {
		pattern := pathToRegexTest(tc.path)
		matches := pattern.MatchString(tc.testURL)
		status := "PASS"
		if matches != tc.expected {
			status = "FAIL"
		}
		fmt.Printf("[%s] %s matches %s: %v (expected: %v)\n", status, tc.testURL, tc.path, matches, tc.expected)
		if matches {
			matchGroups := pattern.FindStringSubmatch(tc.testURL)
			params := extractPathParamsTest(tc.path, matchGroups)
			fmt.Printf("  Params: %v\n", params)
		}
	}
}

func pathToRegexTest(path string) *regexp.Regexp {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			parts[i] = "([^/]+)"
		}
	}
	regexStr := "^" + strings.Join(parts, "/") + "$"
	return regexp.MustCompile(regexStr)
}

func extractPathParamsTest(path string, matches []string) map[string]string {
	params := make(map[string]string)
	parts := strings.Split(path, "/")
	paramIndex := 1
	for _, part := range parts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			paramName := part[1 : len(part)-1]
			if paramIndex < len(matches) {
				params[paramName] = matches[paramIndex]
				paramIndex++
			}
		}
	}
	return params
}

func main() {
	fmt.Println("Testing Path to Regex Conversion...")
	fmt.Println()
	testPathToRegex()
}
