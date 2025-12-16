package main

import (
	"encoding/json"
	"errors"
	"log"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Окно авторизации
func (c *Client) AuthWindow() {
	c.Window.SetTitle("Авторизация")

	nameLabel := widget.NewLabel("Введите логин")
	nameEntry := widget.NewEntry()

	passwordLabel := widget.NewLabel("Введите пароль")
	passwordEntry := widget.NewPasswordEntry()

	submitButton := widget.NewButton("Отправить", func() {
		//Парсим данные в структуру
		log.Println("1")
		var authData AuthorizationData = AuthorizationData{Type: "authorization"}

		authData.Nick = nameEntry.Text
		authData.Password = HashPassword(passwordEntry.Text)

		if !c.Authorize(authData) {
			nameEntry.SetText("")
			passwordEntry.SetText("")
			return
		}

		c.MainMenu()
	})

	register := widget.NewButton("Регистрация", func() {
		c.RegisterWindow()
	})

	content := container.NewVBox(
		nameLabel,
		nameEntry,
		passwordLabel,
		passwordEntry,
		widget.NewLabel(""),
		submitButton,
		register,
	)

	c.Window.SetContent(content)
	c.Window.Show()
}

// Окно регистрации
func (c *Client) RegisterWindow() {
	c.Window.SetTitle("Регистрация")

	errLabel := widget.NewLabel("")

	nameLabel := widget.NewLabel("Введите логин")
	nameEntry := widget.NewEntry()

	passwordLabel := widget.NewLabel("Введите пароль")
	passwordEntry := widget.NewPasswordEntry()

	submitPasswordLabel := widget.NewLabel("Повторите пароль")
	submitPasswordEntry := widget.NewPasswordEntry()

	submitButton := widget.NewButton("Отправить", func() {
		var authData AuthorizationData = AuthorizationData{Type: "registration"}

		authData.Nick = nameEntry.Text

		//Проверяем подтвердил ли пользователь пароль
		if passwordEntry.Text != submitPasswordEntry.Text {
			errLabel.SetText("Пароли не совпадают, проверьте поля ввода!")
			return
		}

		authData.Password = HashPassword(passwordEntry.Text)

		if c.Authorize(authData) {
			c.MainMenu()
		}
	})

	auth := widget.NewButton("Авторизация", func() {
		c.AuthWindow()
	})

	content := container.NewVBox(
		nameLabel,
		nameEntry,
		errLabel,
		passwordLabel,
		passwordEntry,
		submitPasswordLabel,
		submitPasswordEntry,
		widget.NewLabel(""),
		submitButton,
		auth,
	)

	c.Window.SetContent(content)
	c.Window.Show()
}

// Аутентификация
func (c *Client) Authorize(authData AuthorizationData) bool {
	//Шифруем данные пользователя
	encodedData := EncodeData(authData, &c.PublicKey)
	//Отправляем
	c.Conn.Write(encodedData)

	var (
		buf      []byte = make([]byte, 1024)
		jsonData []byte
		response Response
		n        int
		err      error
	)

	n, err = c.Conn.Read(buf)
	if err != nil {
		c.ShowResponse(Response{State: "unauthorized", Error: errors.New("unathorized")})
		return false
	}

	jsonData = buf[:n]
	//Десериализуем ответ сервера
	err = json.Unmarshal(jsonData, &response)
	if err != nil {
		c.ShowResponse(Response{State: "unauthorized", Error: errors.New("unathorized")})
		return false
	}

	if response.Error != nil {
		c.ShowResponse(response)
		return false
	}

	//Если все ОК, парсим данные в структуру User и сохраняем в клиент
	c.User = User{Name: authData.Nick, Password: authData.Password, Authorizated: true}
	//Пишем данные в json файл, для быстрой авторизации
	SaveData(authData)

	return true
}

// Быстрая авторизация используя данные из файла
// Возможно только, если авторизация производится не позже заданного значения времени в БД
func (c *Client) TryAuthWithSavedData() bool {
	//Получаем данные из файла
	var data, err = ParseSavedData()

	if err != nil {
		return false
	}
	//Пробуем авторизоваться с помощью них
	ok := c.Authorize(data)
	if !ok {
		return false
	}
	//Если Авторизация удалась, возвращаем успех
	return true
}
