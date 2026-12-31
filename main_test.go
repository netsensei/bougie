package main

import "testing"

func TestStartupTarget(t *testing.T) {
	for _, tt := range []struct {
		name    string
		file    string
		args    []string
		want    string
		wantErr bool
	}{
		{name: "configured home"},
		{name: "local file", file: "notes.gmi", want: "notes.gmi"},
		{name: "gemini", args: []string{"gemini://example.org/a%20b?q=1"}, want: "gemini://example.org/a%20b?q=1"},
		{name: "gopher", args: []string{"gopher://example.org:70/1"}, want: "gopher://example.org:70/1"},
		{name: "file and URI", file: "notes.gmi", args: []string{"gemini://example.org"}, wantErr: true},
		{name: "two URIs", args: []string{"gemini://a", "gemini://b"}, wantErr: true},
		{name: "malformed escape", args: []string{"gemini://example.org/%"}, wantErr: true},
		{name: "missing host", args: []string{"gopher:///1"}, wantErr: true},
		{name: "unsupported scheme", args: []string{"https://example.org"}, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := startupTarget(tt.file, tt.args)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("startupTarget() = %q, %v; want %q, error: %t", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
