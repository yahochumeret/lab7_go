package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)


type DataPayload struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}


func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		next(w, r)
		
		log.Printf("[%s] %s | Время: %v", r.Method, r.URL.Path, time.Since(start))
	}
}


func helloHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}
	
	time.Sleep(100 * time.Millisecond)
	fmt.Fprintf(w, "Привет! Ты сделал GET запрос на /hello")
}

func dataHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	var data DataPayload
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Ошибка парсинга JSON", http.StatusBadRequest)
		return
	}

	fmt.Printf(" Получен JSON: Имя=%s, Сообщение=%s\n", data.Name, data.Message)
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Данные успешно получены")
}


var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, 
}

var clients = make(map[*websocket.Conn]bool)
var broadcast = make(chan string)

func wsHandler(w http.ResponseWriter, r *http.Request) {
	
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Ошибка апгрейда:", err)
		return
	}
	defer conn.Close()

	clients[conn] = true
	fmt.Println("🔗 Новый клиент подключен к чату")

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			delete(clients, conn)
			fmt.Println("❌ Клиент отключился от чата")
			break
		}
		fmt.Printf("💬 Чат: %s\n", string(msg))
		
		broadcast <- string(msg)
	}
}


func handleMessages() {
	for {
		msg := <-broadcast
		for client := range clients {
			err := client.WriteMessage(websocket.TextMessage, []byte(msg))
			if err != nil {
				client.Close()
				delete(clients, client)
			}
		}
	}
}

func main() {
	
	go handleMessages()

	
	http.HandleFunc("/hello", loggingMiddleware(helloHandler))
	http.HandleFunc("/data", loggingMiddleware(dataHandler))
	http.HandleFunc("/chat", wsHandler)

	fmt.Println(" HTTP Сервер запущен на http://localhost:8081")
	fmt.Println("Доступные пути:")
	fmt.Println("  GET  http://localhost:8081/hello")
	fmt.Println("  POST http://localhost:8081/data")
	fmt.Println("  WS   ws://localhost:8081/chat")

	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatal("Ошибка сервера:", err)
	}
}
