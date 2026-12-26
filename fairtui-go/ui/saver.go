package ui

import (
	"errors"
	"fmt"
	"sync"

	tea "github.com/charmbracelet/bubbletea"

	"fairtui/store"
)

// saver writes scenarios in the background, one at a time and always the latest
// version. Bubble Tea runs commands in no particular order, so without it an
// older edit could be written last.
type saver struct {
	disk    sync.Mutex // held while a file is written, deleted or read
	mu      sync.Mutex // guards pending
	pending map[string]store.Record
}

func newSaver() *saver { return &saver{pending: map[string]store.Record{}} }

// queue makes rec the version to write next. Its command returns no message
// when an earlier command has already written it.
func (s *saver) queue(rec store.Record) tea.Cmd {
	s.mu.Lock()
	s.pending[rec.ID] = rec
	s.mu.Unlock()
	return func() tea.Msg {
		if msg, ok := s.write(rec.ID); ok {
			return msg
		}
		return nil
	}
}

func (s *saver) write(id string) (msg savedMsg, ok bool) {
	s.disk.Lock()
	defer s.disk.Unlock()
	rec, ok := s.take(id)
	if !ok {
		return savedMsg{}, false
	}
	saved, err := store.Save(rec)
	if err != nil {
		s.putBack(rec) // retried by the next save and on exit
	}
	return savedMsg{rec: saved, err: err}, true
}

func (s *saver) delete(id string) error {
	s.disk.Lock()
	defer s.disk.Unlock()
	rec, queued := s.take(id)
	err := store.Delete(id)
	if err != nil && queued {
		s.putBack(rec)
	}
	return err
}

// current is the latest version of a scenario, written or not.
func (s *saver) current(id string) (store.Record, error) {
	s.disk.Lock()
	defer s.disk.Unlock()
	s.mu.Lock()
	rec, ok := s.pending[id]
	s.mu.Unlock()
	if ok {
		return rec, nil
	}
	return store.Load(id)
}

func (s *saver) flush() error {
	s.mu.Lock()
	var ids []string
	for id := range s.pending {
		ids = append(ids, id)
	}
	s.mu.Unlock()
	var errs []error
	for _, id := range ids {
		if msg, _ := s.write(id); msg.err != nil {
			errs = append(errs, fmt.Errorf("%s was not saved: %w", id, msg.err))
		}
	}
	s.disk.Lock() // wait for a write that had already started
	defer s.disk.Unlock()
	return errors.Join(errs...)
}

func (s *saver) take(id string) (store.Record, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.pending[id]
	delete(s.pending, id)
	return rec, ok
}

// putBack keeps rec for a retry unless a newer version was queued meanwhile.
func (s *saver) putBack(rec store.Record) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, newer := s.pending[rec.ID]; !newer {
		s.pending[rec.ID] = rec
	}
}
