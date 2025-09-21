package main

import "testing"

func TestGreet(t *testing.T) {
	want := "hello universe!"
	got := greet("en")

	if got != want {
		t.Errorf("greet() = %v, want %v", got, want)
	}
}

func TestEs(t *testing.T) {
	want := "¡hola universo!"
	got := greet("es")

	if got != want {
		t.Errorf("greet() = %v, want %v", got, want)
	}
}

//parameterized test
func TestGreetAll(t *testing.T) {
	type testCase struct {
		name     string
		language string
		want     string
	}

	testCases := []testCase{
		{name: "English", language: "en", want: "hello universe!"},
		{name: "Spanish", language: "es", want: "¡hola universo!"},
		{name: "French", language: "fr", want: "bonjour l'univers!"},
		{name: "Unknown", language: "de", want: "Sorry, I don't speak de"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := greet(tc.language)
			if got != tc.want {
				t.Errorf("greet(%q) = %v, want %v", tc.language, got, tc.want)
			}
		})
	}
}
