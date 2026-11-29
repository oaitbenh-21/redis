package server

import (
	"fmt"
	"net"
	"redis/internal/engine"
	"redis/internal/storage"
	"redis/resp"
	"strings"
	"sync"
)

func HandleConnection(conn net.Conn, wg *sync.WaitGroup, s *storage.Store) {
	defer wg.Done()
	defer conn.Close()
	executer := engine.CommandExecutor{}

	for {
		buff := make([]byte, 1024)
		count, err := conn.Read(buff)

		if err != nil {
			return
		}

		data := string(buff[:count])

		result, err := resp.Parse(strings.NewReader(data))
		if err != nil {
			engine.ErrorWriter(conn, "ERR Protocol error: "+err.Error())
			continue
		}

		cmd, err := engine.Parse(result)
		if err != nil {
			engine.ErrorWriter(conn, "ERR "+err.Error())
			continue
		}
		switch strings.ToUpper(cmd.Name) {

		// Connection & Server Commands
		case "PING":
			executer.Ping(conn, cmd)

		// Basic String Operations
		case "SET":
			executer.Set(conn, s, cmd)
		case "GET":
			executer.Get(conn, s, cmd)
		case "DEL":
			executer.Delete(conn, s, cmd)
		case "APPEND":
			executer.Append(conn, s, cmd)
		case "STRLEN":
			executer.Strlen(conn, s, cmd)

		// Key Management & Expiration
		case "EXISTS":
			executer.Exists(conn, s, cmd)
		case "EXPIRE":
			executer.Expire(conn, s, cmd)
		// case "TTL":
		// 	executer.TTL(conn, s, cmd)
		case "PERSIST":
			executer.Persist(conn, s, cmd)
		// case "RENAME":
		// 	executer.Rename(conn, s, cmd)
		// case "TYPE":
		// 	executer.Type(conn, s, cmd)

		// Numeric Operations
		case "INCR":
			executer.Incr(conn, s, cmd)
		case "DECR":
			executer.Decr(conn, s, cmd)
		// case "INCRBY":
		// 	executer.IncrBy(conn, s, cmd)
		// case "DECRBY":
		// 	executer.DecrBy(conn, s, cmd)

		// Multiple Key Operations
		// case "MSET":
		// 	executer.MSet(conn, s, cmd)
		// case "MGET":
		// 	executer.MGet(conn, s, cmd)
		// case "MSETNX":
		// 	executer.MSetNX(conn, s, cmd)
		// case "SETNX":
		// 	executer.SetNX(conn, s, cmd)
		// case "GETSET":
		// 	executer.GetSet(conn, s, cmd)

		// Unknown Command
		default:
			engine.ErrorWriter(conn, fmt.Sprintf(
				"ERR unknown command '%s'",
				cmd.Name,
			))
		}
	}
}
