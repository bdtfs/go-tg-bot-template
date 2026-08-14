package conversation

import "github.com/bdtfs/go-tg-bot-template/internal/model"

func (u *UseCase) Echo(text string) model.Echo { return model.Echo{Text: text} }
