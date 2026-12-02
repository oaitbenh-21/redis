package engine

import (
	"fmt"
	"net"
	"redis/internal/storage"
	"strconv"
	"strings"
	"time"
)

func (e *CommandExecutor) Set(conn net.Conn, s *storage.Store, cmd Command) {
	ArgsLength := len(cmd.Args)

	if ArgsLength < 2 || ArgsLength > 4 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'set' command")
		return
	}

	Key := cmd.Args[0]
	Value := cmd.Args[1]

	if ArgsLength == 2 {
		s.Set(Key, Value)
		MessageWriter(conn, "OK")
		return
	}

	if ArgsLength != 4 {
		ErrorWriter(conn, "ERR syntax error")
		return
	}

	Option := strings.ToUpper(cmd.Args[2])
	Duration, Err := strconv.ParseInt(cmd.Args[3], 10, 64)

	if Err != nil || Duration <= 0 {
		ErrorWriter(conn, "ERR invalid expire time in 'set' command")
		return
	}

	switch Option {
	case "EX":
		s.SetWithTTL(Key, Value, time.Duration(Duration)*time.Second)
	case "PX":
		s.SetWithTTL(Key, Value, time.Duration(Duration)*time.Millisecond)
	default:
		ErrorWriter(conn, "ERR syntax error")
		return
	}

	MessageWriter(conn, "OK")
}

func (e *CommandExecutor) Get(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'get' command")
		return
	}

	Value, Exists := s.Get(cmd.Args[0])

	if !Exists {
		MessageWriter(conn, "$-1\r\n")
		return
	}

	BulkStringWriter(conn, Value)
}

func (e *CommandExecutor) MSet(conn net.Conn, s *storage.Store, cmd Command) {
	ArgsLength := len(cmd.Args)

	if ArgsLength < 2 || ArgsLength%2 != 0 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'mset' command")
		return
	}

	for i := 0; i < ArgsLength; i += 2 {
		Key := cmd.Args[i]
		Value := cmd.Args[i+1]

		s.Set(Key, Value)
	}

	MessageWriter(conn, "OK")
}

func (e *CommandExecutor) MGet(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) == 0 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'mget' command")
		return
	}

	var Response strings.Builder

	Response.WriteString(fmt.Sprintf("*%d\r\n", len(cmd.Args)))

	for _, Key := range cmd.Args {
		Value, Exists := s.Get(Key)

		if !Exists {
			Response.WriteString("$-1\r\n")
			continue
		}

		Response.WriteString(fmt.Sprintf("$%d\r\n%s\r\n", len(Value), Value))
	}

	MessageWriter(conn, Response.String())
}

func (e *CommandExecutor) Delete(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) < 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'del' command")
		return
	}

	Deleted := 0

	for _, Key := range cmd.Args {
		if s.Delete(Key) {
			Deleted++
		}
	}

	IntegerWriter(conn, Deleted)
}

func (e *CommandExecutor) Exists(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) < 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'exists' command")
		return
	}

	Count := 0

	for _, Key := range cmd.Args {
		if s.Exists(Key) {
			Count++
		}
	}

	IntegerWriter(conn, Count)
}
