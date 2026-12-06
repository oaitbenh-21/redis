package resp

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func Parse(data []byte) (string, error) {
	reader := bufio.NewReader(bytes.NewReader(data))

	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	if len(line) < 3 || line[0] != '*' || !strings.HasSuffix(line, "\r\n") {
		return "", fmt.Errorf("expected RESP array")
	}

	count, err := strconv.Atoi(strings.TrimSuffix(line[1:], "\r\n"))
	if err != nil || count < 1 {
		return "", fmt.Errorf("invalid array length")
	}

	args := make([]string, 0, count)

	for i := 0; i < count; i++ {
		line, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}

		if len(line) < 3 || line[0] != '$' || !strings.HasSuffix(line, "\r\n") {
			return "", fmt.Errorf("expected bulk string")
		}

		length, err := strconv.Atoi(strings.TrimSuffix(line[1:], "\r\n"))
		if err != nil || length < 0 {
			return "", fmt.Errorf("invalid bulk string length")
		}

		payload := make([]byte, length+2)

		if _, err := io.ReadFull(reader, payload); err != nil {
			return "", err
		}

		if string(payload[length:]) != "\r\n" {
			return "", fmt.Errorf("invalid terminator")
		}

		args = append(args, string(payload[:length]))
	}

	var result strings.Builder

	for i, arg := range args {
		if i > 0 {
			result.WriteByte(' ')
		}

		if i == 0 || i == 1 {
			result.WriteString(strings.ToLower(arg))
		} else {
			fmt.Fprintf(&result, "%q", arg)
		}
	}

	return result.String(), nil
}
