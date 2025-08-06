package main

import "testing"

func TestTwoSum(t *testing.T) {
	result := twoSum([]int {2,11,15,7}, 9)

	if result[0] != 0 && result[1] != 3 {
		t.Fatalf("expected {0,3}")
	}
}