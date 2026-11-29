package engine

import (
	"net"
	"redis/internal/storage"
	"redis/resp"
	"strconv"
	"strings"
	"time"
)

type CommandExecutor struct{}

func (e *CommandExecutor) Ping(conn net.Conn, cmd Command) {
	if len(cmd.Args) > 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'ping' command")
	} else {
		MessageWriter(conn, "PONG")
	}
}

// _____________________________________________________________BASIC STRING OPERATION__________________________________________________________
func (e *CommandExecutor) Set(conn net.Conn, s *storage.Store, cmd Command) {
	ArgsLength := len(cmd.Args)
	if ArgsLength < 2 || ArgsLength > 4 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'set' command")
	} else {
		key := cmd.Args[0]
		value := cmd.Args[1]

		if len(cmd.Args) == 2 {
			s.Set(key, value)
			conn.Write([]byte(resp.SimpleString("OK")))
		} else if len(cmd.Args) != 4 {
			ErrorWriter(conn, "ERR syntax error")
		} else {

			option := strings.ToUpper(cmd.Args[2])
			duration, err := strconv.Atoi(cmd.Args[3])

			if err != nil || duration <= 0 {
				ErrorWriter(conn, "ERR invalid expire time in 'set' command")
			} else {

				switch option {
				case "EX":
					s.SetWithTTL(key, value, time.Duration(duration)*time.Second)

				case "PX":
					s.SetWithTTL(key, value, time.Duration(duration)*time.Millisecond)

				default:
					ErrorWriter(conn, "ERR syntax error")
				}

				MessageWriter(conn, "OK")
			}
		}
	}
}

func (e *CommandExecutor) Get(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'get' command")
	} else {

		value, exists := s.Get(cmd.Args[0])
		if exists {
			MessageWriter(conn, value)
		} else {
			conn.Write([]byte(resp.BulkString("")))
		}

	}
}

func (e *CommandExecutor) Delete(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'del' command")
	} else {
		ok := s.Delete(cmd.Args[0])
		ResponseWriter(conn, ok)
	}
}

func (e *CommandExecutor) Exists(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'exists' command")
	} else {
		ok := s.Exists(cmd.Args[0])
		ResponseWriter(conn, ok)
	}
}

// ____________________________________________________________________TIME OPERATION__________________________________________________________
func (e *CommandExecutor) Persist(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'persist' command")
	} else {
		ok := s.Persist(cmd.Args[0])
		ResponseWriter(conn, ok)
	}
}

func (e *CommandExecutor) Expire(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 2 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'expire' command")
	} else {
		ExpirationTime, err := strconv.Atoi(cmd.Args[1])
		if err != nil {
			ErrorWriter(conn, "ERR wrong argument for 'expire' command")
		}
		ok := s.Expire(cmd.Args[0], ExpirationTime)
		ResponseWriter(conn, ok)
	}
}

func (e *CommandExecutor) Incr(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'incr' command")
	} else {
		ok := s.Increment(cmd.Args[0], 1)
		ResponseWriter(conn, ok)
	}
}

func (e *CommandExecutor) Decr(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'decr' command")
	} else {
		ok := s.Decrement(cmd.Args[0], 1)
		ResponseWriter(conn, ok)
	}
}

func (e *CommandExecutor) DecrBy(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 2 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'decrby' command")
	} else {
		number, err := strconv.Atoi(cmd.Args[1])
		if err != nil {
			ErrorWriter(conn, "ERR wrong argument for 'decrby' command")
		} else {
			ok := s.Decrement(cmd.Args[0], number)
			ResponseWriter(conn, ok)
		}
	}
}

func (e *CommandExecutor) IncrBy(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 2 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'incrby' command")
	} else {
		number, err := strconv.Atoi(cmd.Args[1])
		if err != nil {
			ErrorWriter(conn, "ERR wrong argument for 'incrby' command")
		} else {
			ok := s.Decrement(cmd.Args[0], number)
			ResponseWriter(conn, ok)
		}
	}
}

func (e *CommandExecutor) Append(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 2 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'append' command")
	} else {
		ok := s.Append(cmd.Args[0], cmd.Args[1])
		ResponseWriter(conn, ok)
	}
}

func (e *CommandExecutor) Strlen(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 1 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'append' command")
	} else {
		length := s.Strlen(cmd.Args[0])
		MessageWriter(conn, length)
	}
}

func (e *CommandExecutor) Rename(conn net.Conn, s *storage.Store, cmd Command) {
	if len(cmd.Args) != 2 {
		ErrorWriter(conn, "ERR wrong number of arguments for 'rename' command")
	} else {
		ok := s.Rename(cmd.Args[0], cmd.Args[0])
		ResponseWriter(conn, ok)
	}
}
