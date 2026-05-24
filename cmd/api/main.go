package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/blazeisclone/claude-code-api/pkg/claude"
)

type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

type MessageResponse struct {
	ID           string         `json:"id"`
	Type         string         `json:"type"`
	Role         string         `json:"role"`
	Content      []ContentBlock `json:"content"`
	Model        string         `json:"model"`
	StopReason   string         `json:"stop_reason"`
	StopSequence *string        `json:"stop_sequence"`
	Usage        Usage          `json:"usage"`
}

func HandleCreateMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req claude.CreateMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	result, err := claude.RunClaude(r.Context(), &req)
	if err != nil {
		log.Printf("claude error: %v", err)
		http.Error(w, "claude execution failed", http.StatusInternalServerError)
		return
	}

	if result.IsError {
		http.Error(w, result.Result, http.StatusInternalServerError)
		return
	}

	resp := MessageResponse{
		ID:           fmt.Sprintf("msg_%s", result.SessionID),
		Type:         "message",
		Role:         "assistant",
		Content:      []ContentBlock{{Type: "text", Text: result.Result}},
		Model:        req.Model,
		StopReason:   "end_turn",
		StopSequence: nil,
		Usage:        Usage{},
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Fatalf("encoding error: %v", err)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/messages", HandleCreateMessage)

	addr := ":8080"
	log.Printf("server listening on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
