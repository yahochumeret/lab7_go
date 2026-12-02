package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Ошибка подключения к серверу:", err)
		return
	}
	defer conn.Close()
	fmt.Println(" Подключено к серверу. Введите сообщение (или 'exit'):")

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		if text == "exit" {
			break
		}

		
		_, err := conn.Write([]byte(text + "\n"))
		if err != nil {
			fmt.Println("Ошибка отправки:", err)
			break
		}

		
		response, _ := bufio.NewReader(conn).ReadString('\n')
		fmt.Printf(" Ответ от сервера: %s", response)
	}
	fmt.Println("Клиент завершил работу.")
}
