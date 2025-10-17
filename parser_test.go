package main

import (
	"testing"
)

func TestSetAndGetBasicValues(t *testing.T) {
	s := NewSheet()
	s.SetCell("A1", "42")
	s.SetCell("A2", "true")
	s.SetCell("A3", `"hello"`)

	v1, _ := s.GetCell("A1")
	v2, _ := s.GetCell("A2")
	v3, _ := s.GetCell("A3")

	if v1 != 42.0 {
		t.Errorf("expected 42.0, got %v", v1)
	}

	if v2 != true {
		t.Errorf("expected true, got %v", v2)
	}

	if v3 != `"hello"` {
		t.Errorf("expected \"hello\", got %v", v3)
	}
}

func TestSimpleFormula(t *testing.T) {
	s := NewSheet()
	s.SetCell("A1", "10")
	s.SetCell("A2", "5")
	s.SetCell("A3", "=A1 + A2 * 2")

	v, _ := s.GetCell("A3")
	if v != 20.0 {
		t.Errorf("expected 20.0, got %v", v)
	}
}

func TestDependencyRecalculation(t *testing.T) {
	s := NewSheet()
	s.SetCell("A1", "10")
	s.SetCell("A2", "=A1 + 5")
	s.SetCell("A3", "=A2 * 2")

	v, _ := s.GetCell("A3")
	if v != 30.0 {
		t.Errorf("expected 30.0, got %v", v)
	}

	s.SetCell("A1", "20")
	v, _ = s.GetCell("A3")
	if v != 50.0 {
		t.Errorf("expected 50.0 after A1=20, got %v", v)
	}
}

func TestBooleanAndStringParsing(t *testing.T) {
	s := NewSheet()
	s.SetCell("B1", "true")
	s.SetCell("B2", "false")
	s.SetCell("B3", `"123"`)

	v1, _ := s.GetCell("B1")
	v2, _ := s.GetCell("B2")
	v3, _ := s.GetCell("B3")

	if v1 != true {
		t.Errorf("expected true, got %v", v1)
	}

	if v2 != false {
		t.Errorf("expected false, got %v", v2)
	}

	if v3 != `"123"` {
		t.Errorf("expected \"123\", got %v", v3)
	}
}

func TestCircularDependencyDetection(t *testing.T) {
	s := NewSheet()
	s.SetCell("A1", "=A2 + 1")
	s.SetCell("A2", "=A1 + 1")

	v1, _ := s.GetCell("A1")
	v2, _ := s.GetCell("A2")

	if v1 != nil || v2 != nil {
		t.Errorf("expected nil values due to circular dependency, got A1=%v A2=%v", v1, v2)
	}
}

func TestParenthesesAndOperatorPrecedence(t *testing.T) {
	s := NewSheet()
	s.SetCell("A1", "10")
	s.SetCell("A2", "5")

	s.SetCell("A3", "=A1 + A2 * 2")
	v1, _ := s.GetCell("A3")
	if v1 != 20.0 {
		t.Errorf("expected 20.0, got %v", v1)
	}

	s.SetCell("A4", "=(A1 + A2) * 2")
	v2, _ := s.GetCell("A4")
	if v2 != 30.0 {
		t.Errorf("expected 30.0, got %v", v2)
	}
}
