package engine

import (
	"net"
	"redis/resp"
)

func writeResponse(conn net.Conn, Response []byte) {
	_, _ = conn.Write(Response)
}

func MessageWriter(conn net.Conn, Value string) {
	writeResponse(conn, resp.SimpleString(Value))
}

func ErrorWriter(conn net.Conn, Value string) {
	writeResponse(conn, resp.Error(Value))
}

func IntegerWriter(conn net.Conn, Value int) {
	writeResponse(conn, resp.Integer(int64(Value)))
}

func BulkStringWriter(conn net.Conn, Value string) {
	writeResponse(conn, resp.BulkString(Value))
}

func BoolToStr(Value bool) string {
	if Value {
		return "1"
	}
	return "0"
}

// func BoolToInt(Value bool) int {
// 	if Value {
// 		return 1
// 	}
// 	return 0
// }
