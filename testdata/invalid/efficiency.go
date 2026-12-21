package testdata

import "github.com/retroenv/retrogolib/app/log"

func exampleEfficiency(logger *log.Logger) {
	// Bad: the function call is evaluated before the log level check. Use log.StringFunc.
	logger.Info("Process", log.String("result", expensiveOperation()))
}

func expensiveOperation() string {
	return "result"
}
