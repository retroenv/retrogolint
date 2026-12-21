package testdata

import (
	"fmt"

	"github.com/retroenv/retrogolib/app/log"
)

func exampleHexFormatting(logger *log.Logger) {
	address := 0x1234
	value := 0xABCD

	// Bad: fmt.Sprintf with %X. Use log.Hex.
	logger.Info("Memory", log.String("address", fmt.Sprintf("0x%04X", address)))

	// Bad: fmt.Sprintf with %x. Use log.Hex.
	logger.Debug("Value", log.String("data", fmt.Sprintf("%x", value)))
}
