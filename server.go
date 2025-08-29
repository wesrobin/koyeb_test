package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Allow all origins for POC
		return true
	},
}

var addr = flag.String("addr", "0.0.0.0:8080", "http service address")

func echo(w http.ResponseWriter, r *http.Request) {
	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Print("upgrade:", err)
		return
	}
	defer c.Close()

	// Periodically send something downstream
	go func() {
		tick := time.NewTicker(5 * time.Second)
		var i int
		for {
			select {
			case <-tick.C:
				msg := fmt.Sprintf("Ping %d", i)
				i++
				err := c.WriteMessage(websocket.PingMessage, []byte(msg))
				if err != nil {
					log.Println("loop error:", err)
				}
				log.Println("Ping wrote", i)
			case <-r.Context().Done():
				log.Println("ctx cancelled, exiting...")
				return
			}
		}
	}()

	for {
		if r.Context().Err() != nil {
			log.Print("request context canceled (probably signal from client)")
			// Done
			return
		}
		mt, message, err := c.ReadMessage()
		if err != nil {
			log.Println("read:", err)
			break
		}
		log.Printf("recv: %s", message)
		err = c.WriteMessage(mt, message)
		if err != nil {
			log.Println("write:", err)
			break
		}
	}
}
