package callback_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bdtfs/tg-bot-template/internal/handler/callback"
	"github.com/bdtfs/tg-bot-template/internal/model"
)

type client struct {
	ack   string
	edit  string
	reply model.Reply
}

func (c *client) Send(_ context.Context, _ int64, reply model.Reply) error {
	c.reply = reply
	return nil
}
func (c *client) AnswerCallback(_ context.Context, _, text string) error { c.ack = text; return nil }
func (c *client) Edit(_ context.Context, _ int64, _ int, text string) error {
	c.edit = text
	return nil
}

type useCase struct{ reply model.CallbackReply }

func (u useCase) Callback(string) model.CallbackReply { return u.reply }

func TestHandleEdit(t *testing.T) {
	c := &client{}
	h := callback.New(c, useCase{reply: model.CallbackReply{Acknowledgement: "ok", Message: "done", Edit: true}})
	require.NoError(t, h.Handle(context.Background(), callback.Input{ID: "1", ChatID: 2, MessageID: 3}))
	require.Equal(t, "ok", c.ack)
	require.Equal(t, "done", c.edit)
}
