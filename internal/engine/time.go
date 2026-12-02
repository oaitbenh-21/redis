package engine

import (
	"net"
	"redis/internal/storage"
	"strconv"
)

func (e *CommandExecutor) Persist(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'persist' command")
		return
	}

	MessageWriter(conn, BoolToStr(s.Persist(cmd.Args[0])))
}

func (e *CommandExecutor) Expire(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 2 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'expire' command")
		return
	}

	ExpirationTime, Err := strconv.Atoi(cmd.Args[1])
	if Err != nil {
		ErrorWriter(conn, "ERR value is not an integer or out of range")
		return
	}

	MessageWriter(conn, BoolToStr(s.Expire(cmd.Args[0], ExpirationTime)))
}
