package handler

import (
	"bufio"
	"encoding/json"
	"fmt"

	"github.com/cosmic/backend/internal/ai/router"
	"github.com/cosmic/backend/internal/domain"
	"github.com/cosmic/backend/internal/transport/http/middleware"
	"github.com/cosmic/backend/internal/usecase"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/valyala/fasthttp"
)

type ChatHandler struct {
	chats *usecase.ChatUsecase
	repo  domain.ChatRepository
}

func NewChatHandler(chats *usecase.ChatUsecase, repo domain.ChatRepository) *ChatHandler {
	return &ChatHandler{chats: chats, repo: repo}
}

func (h *ChatHandler) List(c *fiber.Ctx) error {
	list, err := h.repo.ListChats(c.UserContext(), middleware.WorkspaceID(c), c.QueryInt("limit", 50))
	if err != nil {
		return err
	}
	return ok(c, list)
}

type createChatReq struct {
	Title     string `json:"title"`
	ModelHint string `json:"model_hint"`
}

func (h *ChatHandler) Create(c *fiber.Ctx) error {
	var req createChatReq
	_ = c.BodyParser(&req)
	if req.Title == "" {
		req.Title = "New chat"
	}
	chat := &domain.Chat{
		WorkspaceID: middleware.WorkspaceID(c),
		UserID:      middleware.UserID(c),
		Title:       req.Title,
		ModelHint:   req.ModelHint,
	}
	if err := h.repo.CreateChat(c.UserContext(), chat); err != nil {
		return err
	}
	return created(c, chat)
}

func (h *ChatHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	chat, err := h.repo.GetChat(c.UserContext(), middleware.WorkspaceID(c), id)
	if err != nil {
		return err
	}
	messages, err := h.repo.ListMessages(c.UserContext(), id)
	if err != nil {
		return err
	}
	return ok(c, fiber.Map{"chat": chat, "messages": messages})
}

func (h *ChatHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	if err := h.repo.DeleteChat(c.UserContext(), middleware.WorkspaceID(c), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

type sendMessageReq struct {
	Content string `json:"content"`
	Routing struct {
		Mode     string `json:"mode"`     // auto | manual
		Provider string `json:"provider"` // when manual
		Model    string `json:"model"`    // when manual
	} `json:"routing"`
}

// SendMessage streams the assistant response over Server-Sent Events.
func (h *ChatHandler) SendMessage(c *fiber.Ctx) error {
	chatID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	var req sendMessageReq
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	if req.Content == "" {
		return fiber.NewError(fiber.StatusBadRequest, "content required")
	}

	mode := router.ModeAuto
	if req.Routing.Mode == "manual" {
		mode = router.ModeManual
	}

	events, err := h.chats.SendMessage(c.UserContext(), usecase.SendMessageInput{
		WorkspaceID: middleware.WorkspaceID(c),
		UserID:      middleware.UserID(c),
		ChatID:      chatID,
		Content:     req.Content,
		Mode:        mode,
		Provider:    domain.ProviderKind(req.Routing.Provider),
		Model:       req.Routing.Model,
	})
	if err != nil {
		return err
	}

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")

	c.Context().SetBodyStreamWriter(fasthttp.StreamWriter(func(w *bufio.Writer) {
		for ev := range events {
			writeSSE(w, ev)
			if err := w.Flush(); err != nil {
				return // client disconnected
			}
		}
	}))
	return nil
}

func writeSSE(w *bufio.Writer, ev usecase.ChatEvent) {
	var payload any
	switch ev.Type {
	case "meta":
		payload = ev.Meta
	case "delta":
		payload = fiber.Map{"text": ev.Delta}
	case "usage":
		payload = fiber.Map{
			"prompt_tokens":     ev.Usage.PromptTokens,
			"completion_tokens": ev.Usage.CompletionTokens,
			"total_tokens":      ev.Usage.TotalTokens,
			"cost_usd":          ev.Usage.CostUSD,
			"latency_ms":        ev.Usage.LatencyMS,
		}
	case "done":
		payload = fiber.Map{"message_id": ev.MsgID}
	case "error":
		payload = fiber.Map{"message": ev.Err.Error()}
	}
	data, _ := json.Marshal(payload)
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Type, data)
}
