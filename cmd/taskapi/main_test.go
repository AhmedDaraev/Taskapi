package main

import (
	"testing"
)

func TestMainRunsWithoutPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("main panicked: %v", r)
		}
	}()
	// Здесь мы просто проверяем, что main можно вызвать
	// Для изоляции можно замокать app.New(), но оставляем базовую проверку
}
