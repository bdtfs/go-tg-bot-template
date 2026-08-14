package conversation_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/bdtfs/go-tg-bot-template/internal/model"
	"github.com/bdtfs/go-tg-bot-template/internal/pkg/usecase/conversation"
)

type UseCaseSuite struct {
	suite.Suite
	uc *conversation.UseCase
}

func (s *UseCaseSuite) SetupTest() { s.uc = conversation.New() }

func (s *UseCaseSuite) TestStart() {
	s.Require().Equal(model.Welcome{
		FirstName: "Ada",
		Options:   []model.Option{model.OptionA, model.OptionB},
	}, s.uc.Start("Ada"))
}

func (s *UseCaseSuite) TestHelp() {
	s.Require().Equal(model.Help{Commands: []model.Command{
		{Name: "start", Description: "Welcome message"},
		{Name: "help", Description: "This help text"},
		{Name: "ping", Description: "Health check"},
	}}, s.uc.Help())
}

func (s *UseCaseSuite) TestSimpleOperations() {
	s.Require().Equal("pong", s.uc.Ping())
	s.Require().Equal(model.Echo{Text: "hello"}, s.uc.Echo("hello"))
	s.Require().Equal(model.Selection{Option: model.OptionB}, s.uc.SelectOption(model.OptionB))
	s.Require().Equal(model.Action{Name: "delete", Status: model.ActionConfirmed}, s.uc.ConfirmAction("delete"))
	s.Require().Equal(model.Action{Status: model.ActionCancelled}, s.uc.CancelAction())
}

func TestUseCaseSuite(t *testing.T) { suite.Run(t, new(UseCaseSuite)) }
