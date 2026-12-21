package testdata

import (
	"net"

	"github.com/retroenv/retrogolib/app/log"
)

func exampleMethodCalls(logger *log.Logger) {
	addr := &net.TCPAddr{
		IP:   net.IPv4(127, 0, 0, 1),
		Port: 8080,
	}

	// Bad: String method call in log.String. Use log.Stringer.
	logger.Info("Connection", log.String("address", addr.String()))
}
