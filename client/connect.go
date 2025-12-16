package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/json"
	"errors"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Главное меню после успешной аутентификации
func (c *Client) MainMenu() {
	c.Window.SetTitle("Меню")

	connectButton := widget.NewButton("Подключиться", func() {
		c.ConnectingWindow()
	})

	createButton := widget.NewButton("Создать", func() {
		c.CreatingWindow()
	})

	offButton := widget.NewButton("Выключить", func() {
		c.App.Quit()
	})

	//Выставляем цвета для кнопок
	offButton.Importance = widget.DangerImportance

	connectButton.Importance = widget.HighImportance
	createButton.Importance = widget.HighImportance

	buttons := container.NewVBox(
		connectButton,
		createButton,
	)

	content := container.NewBorder(
		nil,
		offButton,
		widget.NewLabel("Nick: "+c.User.Name),
		nil,
		buttons,
	)

	c.Window.SetContent(content)
	c.Window.Show()
}

// Подключение к каналу
func (c *Client) ConnectingWindow() {
	c.Window.SetTitle("Подключение к каналу")

	nameLable := widget.NewLabel("Введите название канала")
	nameEntry := widget.NewEntry()

	passwordLable := widget.NewLabel("Введите пароль канала")
	passwordEntry := widget.NewPasswordEntry()

	submitButton := widget.NewButton("Отправить", func() {
		//Читаем введенные данные
		c.Channel = Channel{Name: nameEntry.Text, Password: passwordEntry.Text}

		//Проверяем подключились мы к каналу или нет
		if !c.SetChannel("connecting") {
			//Если нет, переводим в главное меню
			c.ShowResponse(Response{"Not connected to channel", nil})
			c.MainMenu()
			return
		}

		//Если подключились создаем ключ для шифрования сообщений из пароля канала
		c.Channel.Key = sha256.Sum256([]byte(c.Channel.Password))
		//Запускаем чат
		c.StartChatting()
	})

	toMainMenuButton := widget.NewButton("Выйти в меню", func() {
		c.MainMenu()
	})

	content := container.NewVBox(
		nameLable,
		nameEntry,
		passwordLable,
		passwordEntry,
		widget.NewLabel(""),
		submitButton,
		toMainMenuButton,
	)

	c.Window.SetContent(content)
	c.Window.Show()
}

// Создание канала
func (c *Client) CreatingWindow() {
	c.Window.SetTitle("Создание канала")

	errorLabel := widget.NewLabel("")

	nameLable := widget.NewLabel("Введите название канала")
	nameEntry := widget.NewEntry()

	passwordLable := widget.NewLabel("Введите пароль канала")
	passwordEntry := widget.NewPasswordEntry()

	submitPasswordLable := widget.NewLabel("Повторите пароль канала")
	submitPasswordEntry := widget.NewPasswordEntry()

	submitButton := widget.NewButton("Отправить", func() {
		//Проверяем подтвердил ли пользователь пароль
		if passwordEntry.Text != submitPasswordEntry.Text {
			errorLabel.SetText("Пароли не совпадают!")
			return
		}
		//Парсим введенные данные
		c.Channel = Channel{Name: nameEntry.Text, Password: passwordEntry.Text}

		//Проверяем создался ли канал
		if !c.SetChannel("creating") {
			c.ShowResponse(Response{"Канал не создан", nil})
			c.MainMenu()
		}

		//Создаём ключ из пароля канала
		c.Channel.Key = sha256.Sum256([]byte(c.Channel.Password))

		c.StartChatting()
	})

	toMainMenuButton := widget.NewButton("Выйти в меню", func() {
		c.MainMenu()
	})

	content := container.NewVBox(
		nameLable,
		nameEntry,
		errorLabel,
		passwordLable,
		passwordEntry,
		submitPasswordLable,
		submitPasswordEntry,
		widget.NewLabel(""),
		submitButton,
		toMainMenuButton,
	)

	c.Window.SetContent(content)
	c.Window.Show()
}

// Подключение/Создание канала
func (c *Client) SetChannel(operation string) bool {
	var (
		//Готовим данные
		requestData ConnectToChannel = ConnectToChannel{
			Name:      c.Channel.Name,
			Password:  c.Channel.Password,
			User:      c.User.Name,
			Operation: operation,
		}

		jsonData, encryptedData []byte
		err                     error
	)

	//Сериализуем
	jsonData, err = json.Marshal(requestData)

	if err != nil {
		c.ShowResponse(Response{Error: errors.New("not connected/created")})
		c.MainMenu()
		return false
	}
	//Шифруем
	encryptedData, err = rsa.EncryptOAEP(
		sha256.New(),
		rand.Reader,
		&c.PublicKey,
		jsonData,
		nil,
	)
	if err != nil {
		c.ShowResponse(Response{Error: errors.New("not connected/created")})
		c.MainMenu()
		return false
	}
	//Отправляем зашифрованные данные
	c.Conn.Write(encryptedData)

	var (
		buf      []byte = make([]byte, 1024)
		n        int
		response Response
	)

	jsonData = nil

	//Получаем ответ от сервера
	n, err = c.Conn.Read(buf)

	if err != nil {
		c.ShowResponse(Response{Error: errors.New("not connected/created")})
		c.MainMenu()
		return false
	}

	jsonData = buf[:n]
	//Десериализуем
	err = json.Unmarshal(jsonData, &response)

	if err != nil {
		c.ShowResponse(Response{Error: errors.New("not connected/created")})
		c.MainMenu()
		return false
	}

	if response.Error != nil {
		c.ShowResponse(response)
		c.MainMenu()
		return false
	}
	//Если ошибок не было, возвращаем ответ о том, что подключение/создание прошло успешно
	return true
}
