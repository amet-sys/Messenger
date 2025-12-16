package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Сохранение пользователя в Бд
func (u *User) SaveUser(db *sql.DB) {
	//Проверяем есть ли пользователь с таким ником в БД
	if err := ExistsChecker(u.Name, db); err != nil {
		go u.SendResponse("", errors.New("user already exist"))
		u.Authorized = false
		return
	}

	//Устанавливаем время, когда заканчивается время авторизации
	login_expires_at := (time.Now()).Add(72 * time.Hour)

	//Добавляем данные в БД
	res, err := db.Exec("insert into Users (nickname, password, login_expires_at) values ($1, $2, $3)", u.Name, u.Password, login_expires_at)
	if err != nil {
		logger = Logger{Level: 1, Message: fmt.Sprintf("Не удалось добавить пользователя в БД: %s", err)}
		logger.PrintError()

		//Если ошибка
		//Отправляем ответ пользователю
		go u.SendResponse("", errors.New("unauthorized"))
		u.Authorized = false
		return
	}

	cnt, _ := res.LastInsertId()
	logger = Logger{Level: 1, Message: fmt.Sprintf("Пользователь добавлен под номером: %d", cnt)}
	logger.PrintError()

	u.Authorized = true
}

// Авторизация
func (u *User) Authorize(db *sql.DB) {
	var (
		err            error
		passwordFromDB string
	)

	//Проверяем зарегестрирован ли пользователь
	err = ExistsChecker(u.Name, db)
	if err == nil {
		go u.SendResponse("", errors.New("пользователя с таким именем не существует"))
		u.Authorized = false
		return
	}

	//Получаем пароль пользователя
	err = db.QueryRow("select password from users where nickname = $1", u.Name).Scan(&passwordFromDB)
	if err != nil {
		logger = Logger{Level: 1, Message: fmt.Sprintf("Не удалось выполнить запрос в БД: %s", err)}
		logger.PrintError()

		go u.SendResponse("", errors.New("user undefined"))
		u.Authorized = false

		return
	}

	//Проверяем совпадают ли пароли из бд и введеные пользователем
	if u.Password != passwordFromDB {
		go u.SendResponse("", errors.New("wrong password"))

		u.Authorized = false

		return
	}

	//Обновляем время истечения авторизации
	login_expires_at := (time.Now()).Add(72 * time.Hour)

	res, err := db.Exec("update users set login_expires_at = $1 where nickname = $2", login_expires_at, u.Name)
	if err != nil {
		logger = Logger{Level: 1, Message: fmt.Sprintf("Не удалось выполнить запрос в БД: %s", err)}
		logger.PrintError()

		go u.SendResponse("", errors.New("unauthorized"))
		u.Authorized = false

		return
	}

	cnt, _ := res.RowsAffected()
	logger = Logger{Level: 1, Message: fmt.Sprintf("%d строк обновлено", cnt)}
	logger.PrintError()

	u.Authorized = true
}

// Быстрая авторизация
func (u *User) FastAuth(db *sql.DB) {
	var (
		err              error
		passwordFromDB   string
		login_expires_at time.Time
	)

	//Проверяем существует ли пользователь
	err = ExistsChecker(u.Name, db)
	if err == nil {
		go u.SendResponse("", errors.New("пользователя с таким именем не существует"))
		u.Authorized = false
		return
	}

	//Получаем из БД пароль и время истечения авторизации
	err = db.QueryRow("select password, login_expires_at from users where nickname = $1", u.Name).Scan(&passwordFromDB, &login_expires_at)
	if err != nil {
		logger = Logger{Level: 1, Message: fmt.Sprintf("Не удалось выполнить запрос в БД: %s", err)}
		logger.PrintError()

		go u.SendResponse("", errors.New("unauthorized"))
		u.Authorized = false

		return
	}

	//Проверяем не истекло ли время авторизации
	if time.Now().After(login_expires_at) {
		go u.SendResponse("", errors.New("login time is up"))

		u.Authorized = false

		return
	}

	//Проверяем пароль
	if u.Password != passwordFromDB {
		go u.SendResponse("", errors.New("wrong password"))

		u.Authorized = false

		return
	}

	u.Authorized = true
}

// Отправляем ответ пользователю
func (u *User) SendResponse(state string, err error) {
	var (
		response     Response = Response{State: state, Error: err}
		jsonResponse []byte
	)

	//Сериализуем ответ
	jsonResponse, err = json.Marshal(response)
	if err != nil {
		logger = Logger{Level: 1, Message: fmt.Sprintf("Не удалось сериализовать сообщение об ошибке для пользователя: %s", err)}
		logger.PrintError()
		return
	}

	u.Conn.Write(jsonResponse)
}

// Получение сокета пользователя
func (u *User) GetStrAddress() string {
	return u.Conn.RemoteAddr().String()
}

// Проверка наличия пользователя в БД
func ExistsChecker(Nick string, db *sql.DB) error {
	var exists bool
	//Проверяем существует ли пользователь в БД
	err := db.QueryRow("select exists(select 1 from Users where nickname = $1)", Nick).Scan(&exists)
	if err != nil {
		logger = Logger{Level: 3, Message: fmt.Sprintf("Ошибка запроса в БД: %s", err)}
		logger.PrintError()
		return errors.New(logger.Message)
	}

	//Если не существует отправляем ошибку
	if exists {
		return errors.New("user already exist")
	}

	return nil
}
