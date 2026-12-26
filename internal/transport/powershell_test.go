package transport

import (
	"context"
	"errors"
	"testing"
)

type fakeExec map[string]Output

func (f fakeExec) Run(_ context.Context, command string) (Output, error) {
	out, ok := f[command]
	if !ok {
		return Output{}, errors.New("connection lost")
	}
	return out, nil
}

func TestDetectOS(t *testing.T) {
	unknown := Output{ExitCode: 1, Stderr: []byte("'uname' is not recognized")}
	for want, ex := range map[string][]fakeExec{
		"linux": {
			{"uname -s": {Stdout: []byte("Linux\n")}},
			{"uname -s": {Stdout: []byte("FreeBSD\n")}},
			{"uname -s": unknown, "cmd.exe /c ver": {ExitCode: 127}},
			{}, // the server doesn't answer
		},
		"darwin": {{"uname -s": {Stdout: []byte("Darwin\n")}}},
		"windows": {
			{"uname -s": {Stdout: []byte("MINGW64_NT-10.0-20348\n")}},
			{"uname -s": unknown, "cmd.exe /c ver": {Stdout: []byte("\r\nMicrosoft Windows [Version 10.0.20348.2113]\r\n")}},
		},
	} {
		for i, f := range ex {
			if got := DetectOS(context.Background(), f); got != want {
				t.Errorf("case %d: got %s, want %s", i, got, want)
			}
		}
	}
}

func TestPowerShellQuote(t *testing.T) {
	for in, want := range map[string]string{
		"plain":        "'plain'",
		"it's $x `n":   "'it''s $x `n'",
		"a’; calc; ’b": "'a’’; calc; ’’b'",
	} {
		if got := PowerShellQuote(in); got != want {
			t.Errorf("PowerShellQuote(%q) = %s, want %s", in, got, want)
		}
	}
}
