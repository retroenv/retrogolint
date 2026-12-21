package testdata

import "github.com/retroenv/retrogolib/app/log"

func exampleCorrect(logger *log.Logger) {
	// Correct: uppercase messages and snake_case field names.
	logger.Info("Starting server")
	logger.Info("Loading file", log.String("file_name", "test.txt"))
	logger.Info("Process complete", log.String("process_id", "123"))
}
