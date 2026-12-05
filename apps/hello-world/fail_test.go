package main

import "testing"

// Fails on purpose to exercise the max-failures input of
// filter-jobs-by-dynamodb-state. Remove it to make go_test pass again.
func TestFailOnPurpose(t *testing.T) {
	t.Fatal("failing on purpose to test holding jobs that keep failing")
}
