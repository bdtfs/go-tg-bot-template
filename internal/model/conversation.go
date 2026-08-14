package model

type Option string

const (
	OptionA Option = "option-a"
	OptionB Option = "option-b"
)

type Welcome struct {
	FirstName string
	Options   []Option
}

type Command struct {
	Name        string
	Description string
}

type Help struct {
	Commands []Command
}

type Echo struct {
	Text string
}

type Selection struct {
	Option Option
}

type ActionStatus string

const (
	ActionConfirmed ActionStatus = "confirmed"
	ActionCancelled ActionStatus = "cancelled"
)

type Action struct {
	Name   string
	Status ActionStatus
}
