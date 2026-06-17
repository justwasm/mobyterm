//go:build js
// +build js

package term

import (
	"errors"
	"io"
	"os"
)

// terminalState holds the platform-specific state / console mode for the terminal.
type terminalState struct{}

func stdStreams() (stdIn io.ReadCloser, stdOut, stdErr io.Writer) {
	return os.Stdin, os.Stdout, os.Stderr
}

func getFdInfo(in interface{}) (uintptr, bool) {
	if file, ok := in.(*os.File); ok {
		return file.Fd(), false
	}
	return 0, false
}

func getWinsize(fd uintptr) (*Winsize, error) {
	return nil, errors.New("not a terminal")
}

func setWinsize(fd uintptr, ws *Winsize) error {
	return errors.New("not a terminal")
}

func isTerminal(fd uintptr) bool {
	return false
}

func restoreTerminal(fd uintptr, state *State) error {
	return nil
}

func saveState(fd uintptr) (*State, error) {
	return nil, errors.New("not a terminal")
}

func disableEcho(fd uintptr, state *State) error {
	return errors.New("not a terminal")
}

func setRawTerminal(fd uintptr) (*State, error) {
	return nil, errors.New("not a terminal")
}

func setRawTerminalOutput(fd uintptr) (*State, error) {
	return nil, errors.New("not a terminal")
}

func makeRaw(fd uintptr) (*State, error) {
	return nil, errors.New("not a terminal")
}
