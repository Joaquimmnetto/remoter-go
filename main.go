package main

import (
	"flag"
	"log/slog"
	"os"
	"strings"

	"joaquimneto.github.com/remoter/commands"
	"joaquimneto.github.com/remoter/logging"
)

type Arguments struct {
	target     *string
	key        *string
	dockerfile *string
}

func InitArguments() Arguments {
	args := Arguments{
		target:     flag.String("target", "", "ssh target"),
		key:        flag.String("key", "", "key"),
		dockerfile: flag.String("dockerfile", "", "dockerfile"),
	}
	flag.Parse()
	return args
}

func (args *Arguments) SubCommand() (string, bool) {
	if flag.NArg() > 0 {
		return flag.Arg(0), true
	}
	return "", false
}

func (args *Arguments) TargetHostPattern() string {
	fullTarget := *args.target
	if strings.ContainsRune(fullTarget, '@') {
		parts := strings.Split(fullTarget, "@")
		return parts[1]
	}
	return fullTarget
}

func (args *Arguments) TargetUser() (string, bool) {
	fullTarget := *args.target
	if strings.ContainsRune(fullTarget, '@') {
		parts := strings.Split(fullTarget, "@")
		return parts[0], true
	}
	return "", false
}

func (args *Arguments) Dockerfile() string {
	dockerfilePath := *args.dockerfile
	return dockerfilePath
}

func main() {
	logging.Init()

	args := InitArguments()
	commandArg, found := args.SubCommand()
	if !found {
		commandArg = "exec"
	}
	var command commands.Command
	switch commandArg {
	case "exec":
		command = commands.CreateExecCommand()
	default:
		slog.Error("unknown command", "command", commandArg)
		os.Exit(1)
	}

	exitCode, err := command.Execute()
	if err != nil {
		slog.Error("command failed", "command", commandArg, "error", err)
	}
	os.Exit(exitCode)
}
