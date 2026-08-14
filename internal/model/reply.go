package model

type Button struct {
	Text string
	Data string
}

type Reply struct {
	Text      string
	ParseMode string
	Buttons   [][]Button
}

type CallbackReply struct {
	Acknowledgement string
	Message         string
	Edit            bool
}
