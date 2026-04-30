package store

import (
	"errors"
	"sync"

	"github.com/kkwalking/chat-compatiable/internal/chatcompat"
	"github.com/kkwalking/chat-compatiable/internal/responses"
)

var ErrNotFound = errors.New("response not found")

type Entry struct {
	Response responses.Response
	Messages []chatcompat.Message
}

type Memory struct {
	mu      sync.RWMutex
	entries map[string]Entry
}

func NewMemory() *Memory {
	return &Memory{entries: map[string]Entry{}}
}

func (m *Memory) Save(entry Entry) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries[entry.Response.ID] = cloneEntry(entry)
}

func (m *Memory) Get(id string) (Entry, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	entry, ok := m.entries[id]
	if !ok {
		return Entry{}, false
	}
	return cloneEntry(entry), true
}

func cloneEntry(entry Entry) Entry {
	clone := entry
	clone.Response.Output = append([]responses.OutputItem(nil), entry.Response.Output...)
	clone.Messages = append([]chatcompat.Message(nil), entry.Messages...)
	return clone
}
