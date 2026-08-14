package acknowledge_unknown_callback_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	acknowledge_unknown_callback "github.com/bdtfs/go-tg-bot-template/internal/handler/acknowledge-unknown-callback"
)

type client struct{ id, text string }

func (c *client) AnswerCallback(_ context.Context, id, text string) error {
	c.id, c.text = id, text
	return nil
}

func TestHandleAcknowledgesWithoutText(t *testing.T) {
	client := &client{}
	require.NoError(t, acknowledge_unknown_callback.New(client).Handle(context.Background(), "callback-1"))
	require.Equal(t, "callback-1", client.id)
	require.Empty(t, client.text)
}
