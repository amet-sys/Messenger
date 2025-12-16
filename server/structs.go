package main

import (
	"crypto/rsa"
	"database/sql"
	"log"
	"net"
)

// Структура сервера
type Server struct {
	Listener net.Listener     //Слушатель подключений
	Rooms    map[string]*Room //Хранилице чатов вида Название_чата:Ссылка_на_экземпляр_чата
	Authentication
	Room
	Keys
}

// Структура авторизации
type Authentication struct {
	DB *sql.DB //База данных (sqlite)
}

// Структура ключей
type Keys struct {
	PrivateKey *rsa.PrivateKey
	PublicKey  rsa.PublicKey
}

// Структура для передачи публичного ключа
type KeyData struct {
	N []byte
	E int
}

// Структура чата
type Room struct {
	Name     string          //Название
	Password string          //Пароль
	Creator  string          //Создатель чата
	Members  map[string]User //Участники чата
	Messages [][]byte        //Зашифрованные сообщения
}

// Структура пользователя
type User struct {
	Name       string   //Имя
	Password   string   //Пароль
	Conn       net.Conn //Подключение
	Authorized bool     //Авторизован ли пользователь
}

// Логирование
type Logger struct {
	Level   int    //Уровень лога
	Message string //Сообщение лога
}

// Инкапсуляця и вывод лога
func (l *Logger) PrintError() {
	switch l.Level {
	case 1:
		log.Println("[INFO] " + l.Message)
	case 2:
		log.Println("[WARN] " + l.Message)
	case 3:
		log.Println("[ERROR] " + l.Message)
	case 4:
		log.Println("[FATAL] " + l.Message)
	}
}

// Структура для получения данных на аутентификацию
type AuthorizationData struct {
	Type     string //Тип аутентификации
	Nick     string //Имя пользователя
	Password string //Пароль
}

// Структура для получения данных на создание/подключение чата
type RoomRequest struct {
	Name      string //Название
	Passsword string //Пароль
	User      string //Имя пользователя отправившего данные
	Operation string //Операция(создание/подключение)
}

type Response struct { //Ответ на запрос пользователя(содание канала/подключение к каналу)
	State string
	Error error
}
