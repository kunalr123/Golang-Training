package main

import "testing"

func BenchmarkSum(b *testing.B) {
	for b.Loop() {
		sum(10, 20)
	}
}
func TestSum(t *testing.T) {
	got := sum(10, 20)
	if got != 30 {
		t.Errorf("sum(10,20) = %d; want 30", got)
	}
}

func TestCalc1(t *testing.T) {
	m, d := calc1(100, 20)
	if m != 2000 {
		t.Errorf("first return of calc1(100,20) = %d; want 2000", m)
	}
	if d != 5 {
		t.Errorf("first return of calc1(100,20) = %d; want 5", m)
	}
}
func TestCalc11(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Errorf("calc1 of(100,0) should generate error")
		}
	}()
	calc1(100, 0)
}
