package conversation

import "github.com/bdtfs/go-tg-bot-template/internal/model"

func (u *UseCase) SelectOption(option model.Option) model.Selection {
	return model.Selection{Option: option}
}
