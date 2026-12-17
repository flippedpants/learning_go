package main

import "testing"

func TestHello(t *testing.T) {
	got := Hello("Daksh")
	want := "Hello Daksh"

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
