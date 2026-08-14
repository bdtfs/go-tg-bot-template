package conversation

import "github.com/bdtfs/go-tg-bot-template/internal/model"

func (u *UseCase) Start(firstName string) model.Welcome {
	return model.Welcome{
		FirstName: firstName,
		Options:   []model.Option{model.OptionA, model.OptionB},
	}
}
