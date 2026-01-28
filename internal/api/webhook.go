package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/servel-dev/hooty/internal/chatwoot"
	"github.com/servel-dev/hooty/internal/llm"
)

func (s *Server) handleWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		slog.Error("failed to read body", "error", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	var event chatwoot.WebhookEvent
	if err := json.Unmarshal(body, &event); err != nil {
		slog.Error("failed to parse webhook", "error", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// Only handle incoming messages from contacts
	if event.Event != "message_created" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if event.MessageType != "incoming" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Skip if conversation already has an assignee (human handling)
	if event.Conversation.AssigneeID != 0 {
		slog.Debug("skipping, conversation has assignee", "conversation_id", event.Conversation.ID)
		w.WriteHeader(http.StatusOK)
		return
	}

	slog.Info("processing message",
		"conversation_id", event.Conversation.ID,
		"contact", event.Sender.Name,
	)

	// Build conversation context
	ctx := r.Context()

	// Get relevant knowledge for this query
	knowledgeContext := ""
	if s.cfg.Knowledge.Enabled && s.knowledge.ChannelCount() > 0 {
		knowledgeContext = s.knowledge.BuildContext(
			ctx,
			event.Content,
			s.cfg.Knowledge.MaxDocs,
			s.cfg.Knowledge.MaxChars,
		)
	}

	history := s.memory.GetHistory(event.Conversation.ID)

	// Inject knowledge context as system context if available
	if knowledgeContext != "" {
		// Add knowledge as a system context message at the start
		history = append([]llm.Message{{
			Role:    "system",
			Content: knowledgeContext,
		}}, history...)
	}

	history = append(history, llm.Message{
		Role:    "user",
		Content: event.Content,
	})

	// Check for handoff triggers
	if s.handoff.ShouldHandoff(event.Content, len(history)) {
		slog.Info("triggering handoff", "conversation_id", event.Conversation.ID)
		s.chatwoot.SendMessage(ctx, event.Conversation.ID, s.cfg.Handoff.HandoffMessage)
		s.chatwoot.AssignToTeam(ctx, event.Conversation.ID, s.cfg.Handoff.AssignToTeamID)
		w.WriteHeader(http.StatusOK)
		return
	}

	// Get LLM response
	response, err := s.llm.Complete(ctx, history)
	if err != nil {
		slog.Error("llm completion failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Store in memory
	s.memory.AddMessage(event.Conversation.ID, llm.Message{Role: "user", Content: event.Content})
	s.memory.AddMessage(event.Conversation.ID, llm.Message{Role: "assistant", Content: response})

	// Send response to Chatwoot
	if err := s.chatwoot.SendMessage(ctx, event.Conversation.ID, response); err != nil {
		slog.Error("failed to send message", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
