package main

import (
	"log"
	"net/http"

	"github.com/laoniu12138/ai-agent/internal/config"
	"github.com/laoniu12138/ai-agent/internal/llm"
	"github.com/laoniu12138/ai-agent/internal/server"
	"github.com/laoniu12138/ai-agent/internal/session"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	srv := server.New(session.NewStore(), llm.NewClient(cfg.DeepSeek))
	addr := ":" + cfg.Server.Port

	log.Printf("ai-agent backend listening on %s (model: %s)", addr, cfg.DeepSeek.Model)
	log.Fatal(http.ListenAndServe(addr, srv.Handler()))
}
