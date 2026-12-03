package main

import "testing"

func TestDivide(t *testing.T) {
	got, err := divide("20", "10")
	if err != nil {
		t.Fatalf("divide(20,10) returned error: %v", err)
	}
	if got != 2 {
		t.Errorf("divide(20,10) = %d; want 2", got)
	}
}

func TestDivideInvalidInput(t *testing.T) {
	_, err := divide("abc", "10")
	if err == nil {
		t.Errorf("divide(abc,10) should return an error")
	}
}

func TestDivideByZero(t *testing.T) {
	// defer must be registered before the call that panics
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("divide(100,0) should panic")
		}
	}()
	divide("100", "0")
}
