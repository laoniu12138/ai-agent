package session

import (
	"sync"

	"github.com/laoniu12138/ai-agent/internal/llm"
)

// 每个会话保留的最近消息条数（约 10 轮对话）
const maxHistoryMessages = 20

type Store struct {
	mu       sync.Mutex
	sessions map[string][]llm.Message
}

func NewStore() *Store {
	return &Store{sessions: make(map[string][]llm.Message)}
}

func (s *Store) History(sessionID string) []llm.Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]llm.Message, len(s.sessions[sessionID]))
	copy(out, s.sessions[sessionID])
	return out
}

func (s *Store) Append(sessionID string, msgs ...llm.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := append(s.sessions[sessionID], msgs...)
	if len(h) > maxHistoryMessages {
		h = h[len(h)-maxHistoryMessages:]
	}
	s.sessions[sessionID] = h
}
