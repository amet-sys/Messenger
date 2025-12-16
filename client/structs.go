package main

import (
	"crypto/rsa"
	"net"

	"fyne.io/fyne/v2"
)

// Структура клиента
type Client struct {
	Conn        net.Conn //Подключение
	App         fyne.App
	Window      fyne.Window   //Окно для вывода всех событий
	ErrorWindow fyne.Window   //Окно для вывода ошибок и ответов сервера
	PublicKey   rsa.PublicKey //Публичный ключ

	User
	Channel
}

// Структура для хранения данных о канале
type Channel struct {
	Name     string   //Название канала
	Password string   //Пароль канала
	Key      [32]byte //ключ для шифрования сообщений
	Messages []string //сообщения
}

// Структура для хранения данных о пользователе
type User struct {
	Name         string //Имя
	Password     string //Пароль
	Authorizated bool   //Состояние Авторизован/Неавторизован
}

// Структура сообщения
type Message struct {
	ChannelName string //Название канала
	Name        string //Имя отправителя
	Text        string //Текст
}

// Структура для передачи публичного ключа
type PublicKeyData struct {
	N []byte
	E int
}

// Структура для запроса на подключение
type ConnectToChannel struct {
	Name      string //Название канала
	Password  string //Пароль канала
	User      string //Имя пользователя, который подключается
	Operation string //Операция (подключение/создание)
}

// Струтура для аутентификации на сервере
type AuthorizationData struct {
	Type     string `json:"Type"`     //тип регистрация/авторизация
	Nick     string `json:"Nick"`     //Имя пользователя
	Password string `json:"Password"` //пароль от аккаунта
}

// Ответ на запрос пользователя
type Response struct {
	State string //Общее сообщение
	Error error  //ошибка
}
