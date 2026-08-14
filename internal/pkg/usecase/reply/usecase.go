package reply

import (
	"fmt"
	"strings"

	"github.com/bdtfs/tg-bot-template/internal/model"
)

type UseCase struct{}

func New() *UseCase { return &UseCase{} }

func (u *UseCase) Start(firstName string) model.Reply {
	return model.Reply{
		Text: fmt.Sprintf("Hello, %s!\n\nI'm your bot. Use /help or pick an option.", firstName),
		Buttons: [][]model.Button{{
			{Text: "Option A", Data: "cmd_option_a"},
			{Text: "Option B", Data: "cmd_option_b"},
		}},
	}
}

func (u *UseCase) Help() model.Reply {
	return model.Reply{Text: "<b>Available commands:</b>\n\n/start - Welcome message\n/help - This help text\n/ping - Health check", ParseMode: "HTML"}
}

func (u *UseCase) Ping() model.Reply { return model.Reply{Text: "pong"} }

func (u *UseCase) Echo(text string) model.Reply {
	return model.Reply{Text: fmt.Sprintf("You said: %s", text)}
}

func (u *UseCase) Callback(data string) model.CallbackReply {
	switch {
	case data == "cmd_option_a":
		return model.CallbackReply{Acknowledgement: "Loading...", Message: "You picked <b>Option A</b>."}
	case data == "cmd_option_b":
		return model.CallbackReply{Acknowledgement: "Loading...", Message: "You picked <b>Option B</b>."}
	case strings.HasPrefix(data, "confirm_"):
		action := strings.TrimPrefix(data, "confirm_")
		return model.CallbackReply{Acknowledgement: "Confirmed: " + action, Message: "Confirmed: " + action, Edit: true}
	case strings.HasPrefix(data, "cancel_"):
		return model.CallbackReply{Acknowledgement: "Cancelled", Message: "Cancelled.", Edit: true}
	default:
		return model.CallbackReply{}
	}
}
