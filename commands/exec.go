package commands

type Command interface {
	Execute() (int, error)
}

type ExecCommand struct {
}

func CreateExecCommand() *ExecCommand {
	return nil
}

func (c *ExecCommand) Execute() (int, error) {
	return 0, nil
}
