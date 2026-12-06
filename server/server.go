package server

import (
	"fmt"
	"log"
	"net"
	"redis/internal/storage"
	"sync"
)

func ServerRun() {
	listener, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println(err)
		return
	}
	wg := sync.WaitGroup{}
	s := storage.NewStore()
	for {
		connection, err := listener.Accept()
		switch err {
		case nil:
			wg.Add(1)
			go HandleConnection(connection, &wg, s)
			continue
		case net.ErrClosed:
			// listener was closed (e.g., via defer listener.Close())
			wg.Wait()
			return
		default:
			// handle other errors (log, temporary errors, etc.)
			log.Printf("accept error: %v", err)
		}

	}
}
