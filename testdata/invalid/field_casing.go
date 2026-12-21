package testdata

import "github.com/retroenv/retrogolib/app/log"

func exampleFieldCasing(logger *log.Logger) {
	// Bad: camelCase field name. Use "file_name".
	logger.Info("Loading file", log.String("fileName", "test.txt"))

	// Bad: PascalCase field name. Use "process_id".
	logger.Info("Process", log.Int("ProcessId", 123))

	// Bad: camelCase field name. Use "user_name".
	logger.Info("User", log.String("userName", "alice"))
}
