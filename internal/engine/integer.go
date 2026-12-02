package engine

import (
	"net"
	"redis/internal/storage"
	"strconv"
)

func (e *CommandExecutor) Incr(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'incr' command")
		return
	}

	IntegerWriter(conn, s.Increment(cmd.Args[0], 1))
}

func (e *CommandExecutor) Decr(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'decr' command")
		return
	}

	IntegerWriter(conn, s.Decrement(cmd.Args[0], 1))
}

func (e *CommandExecutor) DecrBy(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 2 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'decrby' command")
		return
	}

	Number, Err := strconv.Atoi(cmd.Args[1])
	if Err != nil {
		ErrorWriter(conn, "ERR value is not an integer or out of range")
		return
	}

	IntegerWriter(conn, s.Decrement(cmd.Args[0], Number))
}

func (e *CommandExecutor) IncrBy(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 2 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'incrby' command")
		return
	}

	Number, Err := strconv.Atoi(cmd.Args[1])
	if Err != nil {
		ErrorWriter(conn, "ERR value is not an integer or out of range")
		return
	}

	IntegerWriter(conn, s.Increment(cmd.Args[0], Number))
}
