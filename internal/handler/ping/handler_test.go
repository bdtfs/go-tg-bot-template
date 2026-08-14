package ping_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bdtfs/tg-bot-template/internal/handler/ping"
	"github.com/bdtfs/tg-bot-template/internal/model"
)

type sender struct{ reply model.Reply }

func (s *sender) Send(_ context.Context, _ int64, reply model.Reply) error {
	s.reply = reply
	return nil
}

type useCase struct{}

func (useCase) Ping() model.Reply { return model.Reply{Text: "pong"} }

func TestHandle(t *testing.T) {
	s := &sender{}
	require.NoError(t, ping.New(s, useCase{}).Handle(context.Background(), 1))
	require.Equal(t, "pong", s.reply.Text)
}
