package conversation

import "github.com/bdtfs/go-tg-bot-template/internal/model"

func (u *UseCase) ConfirmAction(action string) model.Action {
	return model.Action{Name: action, Status: model.ActionConfirmed}
}
