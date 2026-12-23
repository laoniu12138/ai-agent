package server

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/laoniu12138/ai-agent/internal/llm"
	"github.com/laoniu12138/ai-agent/internal/session"
)

type Server struct {
	store  *session.Store
	client *llm.Client
}

func New(store *session.Store, client *llm.Client) *Server {
	return &Server{store: store, client: client}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/chat", s.handleChat)
	return mux
}

type chatRequest struct {
	SessionID string `json:"sessionId"`
	Message   string `json:"message"`
}

type chatResponse struct {
	Reply string `json:"reply"`
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	req.Message = strings.TrimSpace(req.Message)
	if req.Message == "" {
		http.Error(w, "message is required", http.StatusBadRequest)
		return
	}
	if req.SessionID == "" {
		req.SessionID = "default"
	}

	history := s.store.History(req.SessionID)
	messages := make([]llm.Message, 0, len(history)+2)
	messages = append(messages, llm.Message{Role: "system", Content: personaPrompt})
	messages = append(messages, history...)
	messages = append(messages, llm.Message{Role: "user", Content: req.Message})

	reply, err := s.client.Chat(r.Context(), messages)
	if err != nil {
		log.Printf("chat failed: %v", err)
		http.Error(w, "AI 服务暂不可用，请稍后重试", http.StatusBadGateway)
		return
	}

	s.store.Append(req.SessionID,
		llm.Message{Role: "user", Content: req.Message},
		llm.Message{Role: "assistant", Content: reply},
	)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(chatResponse{Reply: reply}); err != nil {
		log.Printf("write response: %v", err)
	}
}
