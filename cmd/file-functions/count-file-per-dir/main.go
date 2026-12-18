package main

import (
	"fmt"
	"golangutils/pkg/file"
	"golangutils/pkg/logger"
	"golangutils/pkg/logic"
	"golangutils/pkg/models"
	"golangutils/pkg/str"

	"main/internal/libs/cobralib"

	"github.com/spf13/cobra"
)

var (
	showOnlyDirsWithMultipleFiles bool
	showOnlyDirsWithOneFile       bool
)

func init() { setupCommand() }

func setupCommand() {
	cobralib.CobraCmd = &cobra.Command{
		Use:   "count-file-per-dir [DIR| ]",
		Short: "Count files each directories have current directory",
	}
	cobralib.CobraCmd.Flags().BoolVarP(&showOnlyDirsWithMultipleFiles, "only-dirs-with-multiple-files", "m", false, "Show only dirs with multiple files inside")
	cobralib.CobraCmd.Flags().BoolVarP(&showOnlyDirsWithOneFile, "only-dirs-with-one-file", "o", false, "Show only dirs with one file inside")
	cobralib.WithWorkingDirDefault()
	cobralib.WithRunArgsStr(process)
}

func process(directoryArg string) {
	var filesInfo models.FileInfo
	var err error
	workingDir := logic.Ternary(str.IsEmpty(directoryArg), cobralib.GetWorkingDir(), directoryArg)
	filesInfo, err = file.ReadDir(workingDir)
	logic.ProcessError(err)
	for _, directory := range filesInfo.Directories {
		info, err := file.ReadDir(file.JoinPath(workingDir, directory))
		if err != nil {
			logger.Error(fmt.Errorf(`Can not read this directory: %s`, directory))
			logger.Error(err)
			continue
		}
		size := len(info.Files)
		entryMessage := fmt.Sprintf(`%s - %d`, directory, size)
		canPrint := false
		if !showOnlyDirsWithMultipleFiles && !showOnlyDirsWithOneFile {
			canPrint = true
		} else {
			if showOnlyDirsWithMultipleFiles && size > 1 {
				canPrint = true
			} else if showOnlyDirsWithOneFile && size == 1 {
				canPrint = true
			}
		}
		if canPrint {
			fmt.Println(entryMessage)
		}
	}
}

func main() {
	cobralib.Run()
}
