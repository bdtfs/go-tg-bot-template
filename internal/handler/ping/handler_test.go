package ping_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
	"github.com/bdtfs/go-tg-bot-template/internal/handler/ping"
)

type sender struct{ message deps.OutboundMessage }

func (s *sender) Send(_ context.Context, message deps.OutboundMessage) error {
	s.message = message
	return nil
}

type useCase struct{}

func (useCase) Ping() string { return "pong" }

func TestHandle(t *testing.T) {
	s := &sender{}
	require.NoError(t, ping.New(s, useCase{}).Handle(context.Background(), 42))
	require.Equal(t, deps.OutboundMessage{ChatID: 42, Text: "pong"}, s.message)
}
