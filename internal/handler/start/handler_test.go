package start_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bdtfs/tg-bot-template/internal/handler/start"
	"github.com/bdtfs/tg-bot-template/internal/model"
)

type sender struct{ reply model.Reply }

func (s *sender) Send(_ context.Context, _ int64, reply model.Reply) error {
	s.reply = reply
	return nil
}

type useCase struct{}

func (useCase) Start(name string) model.Reply { return model.Reply{Text: name} }

func TestHandle(t *testing.T) {
	s := &sender{}
	require.NoError(t, start.New(s, useCase{}).Handle(context.Background(), 1, "Ada"))
	require.Equal(t, "Ada", s.reply.Text)
}
