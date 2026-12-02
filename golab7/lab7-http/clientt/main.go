package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gorilla/websocket"
)

func main() {
	conn, _, err := websocket.DefaultDialer.Dial("ws://localhost:8081/chat", nil)
	if err != nil {
		log.Fatal("Ошибка подключения:", err)
	}
	defer conn.Close()

	fmt.Println("✅ Подключено к чату")

	
	go func() {
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				log.Println("Ошибка чтения:", err)
				return
			}
			fmt.Printf("💬 Получено: %s\n", msg)
		}
	}()

	
	var text string
	for {
		fmt.Print("Ваше сообщение: ")
		_, err := fmt.Fscanln(os.Stdin, &text)
		if err != nil {
			continue
		}
		if err := conn.WriteMessage(websocket.TextMessage, []byte(text)); err != nil {
			log.Println("Ошибка отправки:", err)
			break
		}
	}
}
