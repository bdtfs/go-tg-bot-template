package reply_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bdtfs/tg-bot-template/internal/pkg/usecase/reply"
)

func TestStart(t *testing.T) {
	got := reply.New().Start("Ada")
	require.Contains(t, got.Text, "Ada")
	require.Len(t, got.Buttons, 1)
}

func TestCallback(t *testing.T) {
	got := reply.New().Callback("confirm_delete")
	require.True(t, got.Edit)
	require.Equal(t, "Confirmed: delete", got.Message)
}
