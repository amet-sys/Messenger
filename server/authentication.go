package main

import (
	"crypto/rsa"
	"database/sql"
	"fmt"
	"net"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Подключение к БД
func (auth *Authentication) DBConnection() {
	var err error
	//Инициализация подключения
	auth.DB, err = sql.Open("sqlite3", "users.db")
	if err != nil {
		logger = Logger{Level: 4, Message: fmt.Sprintf("Ошибка подключения к базе данных: %s", err)}
		logger.PrintError()
		return
	}

	//Горутина для проверки соединения с БД
	go func() {
		for {
			//Пинг запрос для проверки, если возвращается ошибка, то закрываем подключение с БД и отключаем сервер
			err = auth.DB.Ping()
			if err != nil {
				logger = Logger{Level: 4, Message: fmt.Sprintf("Подключение с базой данных прервано: %s", err)}
				logger.PrintError()
				auth.DB.Close()
			}

			logger = Logger{Level: 1, Message: "Подключение с базой стабильное"}
			logger.PrintError()

			//Период между запросами 1 мин
			time.Sleep(1 * time.Minute)
		}
	}()

	//Проверка инициализации БД
	if auth.DB == nil {
		logger = Logger{Level: 4, Message: "База данных не была инициализирована"}
		logger.PrintError()
	}

	//Запускаем генерацию таблиц
	auth.CreateTables()
}

// Генератор таблиц
func (auth *Authentication) CreateTables() {
	//Схема таблицы Users
	schema := `
		CREATE TABLE IF NOT EXISTS Users(
			id INTEGER PRIMARY KEY,
			nickname VARCHAR(255),
			password VARCHAR(255),
			login_expires_at DATETIME
		)
	`
	//Инициализируем схему
	if _, err := auth.DB.Exec(schema); err != nil {
		logger = Logger{Level: 4, Message: fmt.Sprintf("Не удалось инициализировать схему БД: %s", err)}
		logger.PrintError()
		return
	}
}

// Инициализация нового пользователя
func (auth *Authentication) NewConnectedUser(conn net.Conn, key *rsa.PrivateKey) User {
	var (
		buf      []byte = make([]byte, 1024)
		n        int
		err      error
		jsonData []byte
		data     AuthorizationData
	)

	//Принимаем данные
	n, err = conn.Read(buf)
	if err != nil {
		logger = Logger{Level: 3, Message: fmt.Sprintf("Ошибка получения данных от клиента: %s", err)}
		logger.PrintError()
		return User{}
	}

	jsonData = buf[:n]

	//Декодируем их с помощью приватного ключа сервера
	data, err = DecodeAuthData(jsonData, key)
	if err != nil {
		return User{}
	}

	//Формируем структуру с данными о новом подключенном пользователе
	var User User = User{Name: data.Nick, Password: data.Password, Conn: conn, Authorized: false}

	//Проверяем что хотел сделать пользователь
	switch data.Type {
	//Регистрируем
	case "registration":
		User.SaveUser(auth.DB)

	//Авторизовываем
	case "authorization":
		User.Authorize(auth.DB)

	//Авторизация с помощью сохранённых данных на стороне клиента
	case "auto_auth":
		User.FastAuth(auth.DB)
	}

	return User
}
