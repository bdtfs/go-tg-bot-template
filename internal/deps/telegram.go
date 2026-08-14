package deps

import "context"

type UpdateHandler func(context.Context, Update) error

type Update struct {
	ID       int
	Message  *Message
	Callback *Callback
}

type Message struct {
	ChatID    int64
	Text      string
	FirstName string
	IsCommand bool
	Command   string
}

type Callback struct {
	ID      string
	Message *CallbackMessage
	Data    string
}

type CallbackMessage struct {
	ChatID    int64
	MessageID int
}

type OutboundMessage struct {
	ChatID    int64
	Text      string
	ParseMode string
	Buttons   [][]Button
}

type Button struct {
	Text string
	Data string
}
