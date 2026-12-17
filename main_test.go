package main

import (
	"bytes"
	"testing"
)

func TestHello(t *testing.T) {
	var buf bytes.Buffer
	hello(&buf)

	got := buf.String()
	want := "Hello World\n"

	if got != want {
		t.Errorf("hello() = %q, want %q", got, want)
	}
}

func TestHelloOutput(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{
			name: "prints Hello World with newline",
			want: "Hello World\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			hello(&buf)

			if got := buf.String(); got != tt.want {
				t.Errorf("hello() output = %q, want %q", got, tt.want)
			}
		})
	}
}
