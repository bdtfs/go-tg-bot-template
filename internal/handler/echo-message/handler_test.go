package echo_message_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
	echo_message "github.com/bdtfs/go-tg-bot-template/internal/handler/echo-message"
	"github.com/bdtfs/go-tg-bot-template/internal/model"
)

type sender struct{ message deps.OutboundMessage }

func (s *sender) Send(_ context.Context, message deps.OutboundMessage) error {
	s.message = message
	return nil
}

type useCase struct{}

func (useCase) Echo(text string) model.Echo { return model.Echo{Text: text} }

func TestHandle(t *testing.T) {
	s := &sender{}
	require.NoError(t, echo_message.New(s, useCase{}).Handle(context.Background(), 42, "hello"))
	require.Equal(t, deps.OutboundMessage{ChatID: 42, Text: "You said: hello"}, s.message)
}
