package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func main() {
	port := ":8080"
	listener, err := net.Listen("tcp", port)
	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
		return
	}

	fmt.Printf(" TCP Сервер запущен на порту %s\n", port)

	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(context.Background())

	
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		fmt.Println("\n Получен сигнал остановки. Завершаю работу...")
		cancel()         
		listener.Close() 
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				
				fmt.Println("Ожидаю завершения активных соединений...")
				wg.Wait() 
				fmt.Println(" Сервер успешно остановлен.")
				return
			default:
				fmt.Println("Ошибка подключения:", err)
				continue
			}
		}

		
		wg.Add(1)
		go handleConnection(conn, &wg)
	}
}

func handleConnection(conn net.Conn, wg *sync.WaitGroup) {
	defer wg.Done()
	defer conn.Close()

	fmt.Printf(" Новое подключение: %s\n", conn.RemoteAddr())

	reader := bufio.NewReader(conn)
	for {
		
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf(" Клиент %s отключился\n", conn.RemoteAddr())
			return
		}

		fmt.Printf(" [%s] Пришло сообщение: %s", conn.RemoteAddr(), message)

		
		response := fmt.Sprintf("Сервер получил: %s", message)
		conn.Write([]byte(response))
	}
}
