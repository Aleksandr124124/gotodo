package main

import (
	"testing"
	"time"
)

func TestValidateDue(t *testing.T) {
	err := validateDue("2026-12-31")

	if err != nil {
		t.Errorf("Ожидалась корректная дата, получена ошибка: %v", err)
	}
}
func TestValidateDueInvalid(t *testing.T) {
	err := validateDue("2026-13-45")

	if err == nil {
		t.Error("Ожидалась ошибка для некорректной даты")
	}
}
func TestIsOverdue(t *testing.T) {
	task := Task{
		Text:     "Тестовая задача",
		Done:     false,
		Priority: "high",
		Due:      "2020-01-01",
	}

	if !isOverdue(task) {
		t.Error("Задача должна быть просроченной")
	}
}
func TestIsOverdueCompleted(t *testing.T) {
	task := Task{
		Text:     "Выполненная задача",
		Done:     true,
		Priority: "high",
		Due:      "2020-01-01",
	}

	if isOverdue(task) {
		t.Error("Выполненная задача не должна считаться просроченной")
	}
}
func TestIsOverdueWithoutDue(t *testing.T) {
	task := Task{
		Text:     "Задача без срока",
		Done:     false,
		Priority: "medium",
		Due:      "",
	}

	if isOverdue(task) {
		t.Error("Задача без срока не должна считаться просроченной")
	}
}
func TestIsOverdueFuture(t *testing.T) {
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")

	task := Task{
		Text:     "Будущая задача",
		Done:     false,
		Priority: "medium",
		Due:      tomorrow,
	}

	if isOverdue(task) {
		t.Error("Задача с будущим сроком не должна считаться просроченной")
	}
}
func TestColorize(t *testing.T) {
	result := colorize("Hello", ColorRed)
	expected := "\033[31mHello\033[0m"

	if result != expected {
		t.Errorf("Ожидалось %q, получено %q", expected, result)
	}
}
func TestColorPriority(t *testing.T) {
	tests := []struct {
		priority string
		expected string
	}{
		{"high", "\033[31mHIGH\033[0m"},
		{"medium", "\033[33mMEDIUM\033[0m"},
		{"low", "\033[34mLOW\033[0m"},
		{"unknown", "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.priority, func(t *testing.T) {
			result := colorPriority(tt.priority)

			if result != tt.expected {
				t.Errorf("Ожидалось %q, получено %q",
					tt.expected, result)
			}
		})
	}
}
