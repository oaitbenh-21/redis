package server

import (
	"net"
	"redis/resp"
)

func ResponseWriter(conn net.Conn, value bool) {
	if value {
		conn.Write([]byte(resp.SimpleString("true")))
	} else {
		conn.Write([]byte(resp.SimpleString("false")))
	}
}

func MessageWriter(conn net.Conn, value string) {
	conn.Write([]byte(resp.SimpleString(value)))
}

func ErrorWriter(conn net.Conn, value string) {
	conn.Write([]byte(resp.Error(value)))
}
