package engine

import (
	"net"
)

type CommandExecutor struct{}

func (e *CommandExecutor) Ping(conn net.Conn, cmd Command) {
	if len(cmd.Args) > 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'ping' command")
		return
	}

	if len(cmd.Args) == 1 {
		BulkStringWriter(conn, cmd.Args[0])
		return
	}

	MessageWriter(conn, "PONG")
}
