package engine

import (
	"net"
	"redis/internal/storage"
)

func (e *CommandExecutor) Append(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 2 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'append' command")
		return
	}

	Length := s.Append(cmd.Args[0], cmd.Args[1])

	IntegerWriter(conn, Length)
}

func (e *CommandExecutor) Strlen(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'strlen' command")
		return
	}

	Length := s.Strlen(cmd.Args[0])

	IntegerWriter(conn, Length)
}

func (e *CommandExecutor) Rename(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 2 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'rename' command")
		return
	}

	Source := cmd.Args[0]
	Destination := cmd.Args[1]

	if Source == Destination {
		if !s.Exists(Source) {
			ErrorWriter(conn, "ERR no such key")
			return
		}

		MessageWriter(conn, "OK")
		return
	}

	Success := s.Rename(Source, Destination)

	if !Success {
		ErrorWriter(conn, "ERR no such key")
		return
	}

	MessageWriter(conn, "OK")
}
