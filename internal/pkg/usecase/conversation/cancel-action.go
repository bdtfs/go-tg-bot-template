package conversation

import "github.com/bdtfs/go-tg-bot-template/internal/model"

func (u *UseCase) CancelAction() model.Action {
	return model.Action{Status: model.ActionCancelled}
}
