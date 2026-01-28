package memory

import (
	"sync"

	"github.com/servel-dev/hooty/internal/llm"
)

// Store provides in-memory conversation history storage
type Store struct {
	mu       sync.RWMutex
	history  map[int][]llm.Message // conversationID -> messages
	maxSize  int                   // max messages per conversation
}

func NewStore() *Store {
	return &Store{
		history: make(map[int][]llm.Message),
		maxSize: 50, // Keep last 50 messages per conversation
	}
}

// GetHistory returns the conversation history for a given conversation ID
func (s *Store) GetHistory(conversationID int) []llm.Message {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if messages, ok := s.history[conversationID]; ok {
		// Return a copy to avoid race conditions
		result := make([]llm.Message, len(messages))
		copy(result, messages)
		return result
	}
	return nil
}

// AddMessage adds a message to the conversation history
func (s *Store) AddMessage(conversationID int, msg llm.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.history[conversationID] = append(s.history[conversationID], msg)

	// Trim if exceeds max size
	if len(s.history[conversationID]) > s.maxSize {
		s.history[conversationID] = s.history[conversationID][len(s.history[conversationID])-s.maxSize:]
	}
}

// Clear removes all messages for a conversation
func (s *Store) Clear(conversationID int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.history, conversationID)
}

// GetMessageCount returns the number of messages in a conversation
func (s *Store) GetMessageCount(conversationID int) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.history[conversationID])
}
