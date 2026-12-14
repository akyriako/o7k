package resource

type NavigateMsg struct {
	Resource string
	ID       string
}

type NavigateFilteredMsg struct {
	Resource string
	Field    string
	Value    string
}

type NavigateFilteredMultiMsg struct {
	Resource string
	Field    string
	Values   []string
}

type DetailsMsg struct {
	ID          string
	Content     any
	Err         error
	WrapContent *bool
}

type NavigateScopedMsg struct {
	Resource string
	Scope    map[string]string
}

type ErrorMsg struct {
	Err error
}

type CommandCompletedMsg struct {
	LoadID              uint64
	RefreshOnCompletion bool
}

type LaunchTerminalMsg struct {
	Command string
	Args    []string
}

type FormMsg struct {
	Form Form
}

type FormResultMsg struct {
	ID     string
	Values FormValues
}
