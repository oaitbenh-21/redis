package server

import (
	"fmt"
	"net"
	"redis/internal/engine"
	"redis/internal/storage"
	"redis/resp"
	"strconv"
	"strings"
	"sync"
	"time"
)

func HandleConnection(conn net.Conn, wg *sync.WaitGroup, s *storage.Store) {
	defer wg.Done()
	defer conn.Close()

	for {
		buff := make([]byte, 1024)
		count, err := conn.Read(buff)

		if err != nil {
			return
		}

		data := string(buff[:count])

		result, err := resp.Parse(strings.NewReader(data))
		if err != nil {
			ErrorWriter(conn, "ERR Protocol error: "+err.Error())
			continue
		}

		cmd, err := engine.Parse(result)
		if err != nil {
			ErrorWriter(conn, "ERR "+err.Error())
			continue
		}

		switch strings.ToUpper(cmd.Name) {

		case "PING":
			if len(cmd.Args) > 1 {
				ErrorWriter(conn, "ERR wrong number of arguments for 'ping' command")
				continue
			}

			MessageWriter(conn, "PONG")

		case "SET":
			if len(cmd.Args) < 2 {
				ErrorWriter(conn, "ERR wrong number of arguments for 'set' command")
				continue
			}

			key := cmd.Args[0]
			value := cmd.Args[1]

			if len(cmd.Args) == 2 {
				s.Set(key, value)
				conn.Write([]byte(resp.SimpleString("OK")))
				continue
			}

			if len(cmd.Args) != 4 {
				ErrorWriter(conn, "ERR syntax error")
				continue
			}

			option := strings.ToUpper(cmd.Args[2])
			duration, err := strconv.Atoi(cmd.Args[3])

			if err != nil || duration <= 0 {
				ErrorWriter(conn, "ERR invalid expire time in 'set' command")
				continue
			}

			switch option {
			case "EX":
				s.SetWithTTL(key, value, time.Duration(duration)*time.Second)

			case "PX":
				s.SetWithTTL(key, value, time.Duration(duration)*time.Millisecond)

			default:
				ErrorWriter(conn, "ERR syntax error")
				continue
			}

			conn.Write([]byte(resp.SimpleString("OK")))

		case "GET":
			if len(cmd.Args) != 1 {
				ErrorWriter(conn, "ERR wrong number of arguments for 'get' command")
				continue
			}

			value, exists := s.Get(cmd.Args[0])
			if !exists {
				conn.Write([]byte(resp.BulkString("")))
				continue
			}

			MessageWriter(conn, value)

		case "DEL":
			if len(cmd.Args) != 1 {
				ErrorWriter(conn, "ERR wrong number of arguments for 'del' command")
				continue
			}

			ok := s.Delete(cmd.Args[0])
			ResponseWriter(conn, ok)

		case "PERSIST":
			if len(cmd.Args) != 1 {
				ErrorWriter(conn, "ERR wrong number of arguments for 'persist' command")
				continue
			}

			ok := s.Persist(cmd.Args[0])
			ResponseWriter(conn, ok)

		default:
			ErrorWriter(conn, fmt.Sprintf(
				"ERR unknown command '%s'",
				cmd.Name,
			))
		}
	}
}
