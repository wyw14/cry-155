package journal

import (
	"bufio"
	"encoding/json"
	"github.com/wyw14/cry-155/internal/model"
	"io"
	"os"
	"sync"
)

type Store struct {
	mu     sync.Mutex
	path   string
	events []model.Event
}

func NewStore(path string) *Store { return &Store{path: path, events: make([]model.Event, 0, 32)} }

func (s *Store) Append(event model.Event) error {
	line, err := Encode(event)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.path != "" {
		file, openErr := os.OpenFile(s.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
		if openErr != nil {
			return openErr
		}
		defer file.Close()
		if _, err = file.Write(append(line, 10)); err != nil {
			return err
		}
	}
	s.events = append(s.events, event)
	return nil
}

func (s *Store) Snapshot() []model.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]model.Event(nil), s.events...)
}

func ReadEvents(reader io.Reader) ([]model.Event, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	result := make([]model.Event, 0, 16)
	for scanner.Scan() {
		var event model.Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, err
		}
		result = append(result, event)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
