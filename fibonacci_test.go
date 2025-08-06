package main

import "testing"

func TestFibonacci(t *testing.T) {
	actual := fibonacci(6)

	if actual != 8 {
		t.Error("Current value is ", actual)
		t.Error("expected value of 8 at position 6.")
	}
}