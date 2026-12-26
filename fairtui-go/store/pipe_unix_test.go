//go:build unix

package store

import (
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestList_SkipsNamedPipes(t *testing.T) {
	useTempHome(t)
	dir, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe.json"), 0o600); err != nil {
		t.Skip(err)
	}
	done := make(chan []string, 1)
	go func() { _, unreadable, _ := List(); done <- unreadable }()
	select {
	case unreadable := <-done:
		if len(unreadable) != 1 {
			t.Errorf("unreadable = %q", unreadable)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("List is waiting on a named pipe")
	}
}
