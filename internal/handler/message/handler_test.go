package message_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bdtfs/tg-bot-template/internal/handler/message"
	"github.com/bdtfs/tg-bot-template/internal/model"
)

type sender struct{ reply model.Reply }

func (s *sender) Send(_ context.Context, _ int64, reply model.Reply) error {
	s.reply = reply
	return nil
}

type useCase struct{}

func (useCase) Echo(text string) model.Reply { return model.Reply{Text: text} }

func TestHandle(t *testing.T) {
	s := &sender{}
	require.NoError(t, message.New(s, useCase{}).Handle(context.Background(), 1, "hello"))
	require.Equal(t, "hello", s.reply.Text)
}
