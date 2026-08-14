package acknowledge_unknown_callback

import "context"

type client interface {
	AnswerCallback(ctx context.Context, callbackID, text string) error
}

type Handler struct{ client client }

func New(client client) *Handler { return &Handler{client: client} }

func (h *Handler) Handle(ctx context.Context, callbackID string) error {
	return h.client.AnswerCallback(ctx, callbackID, "")
}
