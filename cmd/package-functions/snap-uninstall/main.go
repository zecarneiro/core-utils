package main

import (
	"errors"
	"fmt"
	"golangutils/pkg/console"
	"golangutils/pkg/exe"
	"golangutils/pkg/file"
	"golangutils/pkg/logger"
	"golangutils/pkg/logic"
	"golangutils/pkg/models"
	"golangutils/pkg/system"

	"main/internal/libs"
	"main/internal/libs/cobralib"

	"github.com/spf13/cobra"
)

func init() { setupCommand() }

func setupCommand() {
	cobralib.CobraCmd = &cobra.Command{
		Use:   "snap-uninstall <app>",
		Short: "Uninstall snap app",
		Args:  cobra.ExactArgs(1),
	}
	cobralib.WithRunArgsStr(process)
}

func deleteDir(dir string) {
	if file.IsDir(dir) {
		logger.Info("Deleting directory: " + dir)
		logic.ProcessError(file.DeleteDirectory(dir))
	}
}

func process(app string) {
	if !system.IsAdmin() {
		logic.ProcessError(errors.New(system.NeedAdminAccessMsg))
	}
	cmdInfo := models.Command{Verbose: true}
	configDir := file.JoinPath(system.HomeDir(), "snap", app)
	configSystemDir := file.JoinPath("/snap", app)
	cmdInfo.Cmd = fmt.Sprintf("sudo snap remove --purge %s", app)
	logic.ProcessError(exe.ExecRealTime(cmdInfo))
	cmdInfo.Cmd = "snap saved"
	logic.ProcessError(exe.ExecRealTime(cmdInfo))
	response := console.ReadUserInput("Insert the number on the line of App(ENTER TO SKIP): ")
	if len(response) > 0 {
		cmdInfo.Cmd = fmt.Sprintf("sudo snap forget %s", response)
		logic.ProcessError(exe.ExecRealTime(cmdInfo))
	}
	deleteDir(configDir)
	deleteDir(configSystemDir)
	libs.ShowCleanupAppMessage(app)
}

func main() {
	cobralib.Run()
}
