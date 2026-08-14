package conversation

import "github.com/bdtfs/go-tg-bot-template/internal/model"

func (u *UseCase) Help() model.Help {
	return model.Help{Commands: []model.Command{
		{Name: "start", Description: "Welcome message"},
		{Name: "help", Description: "This help text"},
		{Name: "ping", Description: "Health check"},
	}}
}
