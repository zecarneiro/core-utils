package libs

import (
	"fmt"
	"golangutils/pkg/enums"
	"golangutils/pkg/logger"
	"golangutils/pkg/slice"
)

func GetValidShellMsg(parentName string, validShellList []enums.ShellType) error {
	return fmt.Errorf("%s - Running [%s]-specific command only", parentName, slice.ObjArrayToStringBySep(validShellList, ","))
}

func ShowCleanupAppMessage(appName string) {
	logger.Separator()
	logger.Info(fmt.Sprintf("Please, Run this command to cleanup all config's and files from this app: %s", appName))
	logger.Info(fmt.Sprintf("cleanup-app %s", appName))
}
