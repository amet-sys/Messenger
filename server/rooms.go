package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// Инициализация чата
func NewRoom(Name, Password, Creator string) *Room {
	return &Room{Name: Name, Password: Password, Creator: Creator, Members: make(map[string]User)}
}

// Добавлние нового участника в чат
func (r *Room) AddMember(member User) {
	r.Members[member.GetStrAddress()] = member
}

// Слушатель сообщений от участника чата
func (r *Room) MessageListener(member User) {
	var (
		message []byte
		err     error
		buf     []byte = make([]byte, 1024)
		n       int
	)

	for {
		//Получаем зашифрованное сообщение
		n, err = member.Conn.Read(buf)
		if err != nil {
			logger = Logger{Level: 1, Message: fmt.Sprintf("Пользователь отключился %s", err)}
			logger.PrintError()
			return
		}

		message = buf[:n]

		if r.CheckLogout(message) {
			delete(r.Members, member.GetStrAddress())

			go r.MessageSender([]byte(fmt.Sprintf("Server: Пользователь %s покинул чат", member.Name)))

			return
		}

		//Добавляем в список сообщений чата
		r.Messages = append(r.Messages, message)

		//Включаем рассылку сообщений в горутине
		go r.MessageSender(message)
	}
}

// Рассылатель сообщений
func (r *Room) MessageSender(message []byte) {
	var err error
	//Рассылаем сообщения каждому участнику чата
	for _, user := range r.Members {
		if _, err = user.Conn.Write(message); err != nil {
			logger = Logger{Level: 1, Message: fmt.Sprintf("Не удалось отправить сообщение %s", err)}
		}
	}
}

// Проверка колличества сообщений в списке сообщений чата
// Если больше 50 сообщений, уменьшаем их количество чтобы не перегружать сервер
func (r *Room) MessageCountChecker() {
	for {
		if len(r.Messages) > 50 {
			r.Messages = r.Messages[len(r.Messages)-50:]
		}

		//Таймаут минута
		time.Sleep(1 * time.Minute)
	}
}

func (r *Room) CheckLogout(message []byte) bool {
	var (
		logout struct{ Logout bool }
		err    error
	)
	//Пробуем десериализовать сообщение в структуру
	err = json.Unmarshal(message, &logout)
	if err != nil {
		//Если не удалось, значит пользователь не хотел выходить из чата
		return false
	}

	return logout.Logout
}
