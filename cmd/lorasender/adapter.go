package main

type LoraSenderAdapter struct {
	ComdAdapter CmdAdapter
	LibAdapter LibraryAdapter
	Options []string
}

type CmdAdapter struct{}
type LibraryAdapter struct{}

type LoraSender interface {
	// expects a string with header and co
	SendRequestString(string) error
// plain text message, (of a user)
	SendText(string) error
}

func NewLoraAdapter(host_port string) *LoraSenderAdapter {
	return &LoraSenderAdapter{
		// ComdAdapter: CmdAdapter{},
		// LibAdapter: LibraryAdapter{},
	}
}

func (lAda *LoraSenderAdapter) InitCmdAdapater(localFilePath string) error {


	lAda.ComdAdapter = CmdAdapter{}

	return nil
}

func (c CmdAdapter) SendRequestString(s string) error {
	return nil
}

// plain text message, (of a user)
func (c CmdAdapter) SendText(s string) error {
	return nil
}

func (l *LoraSenderAdapter) SendRequestString(s string) error {

	return nil
}
// plain text message, (of a user)

func (l *LoraSenderAdapter) SendText(s string) error {

	return nil
}

