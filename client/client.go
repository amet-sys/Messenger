// Команда для компиляции, чтобы открывался только GUI без CLI
// go build -ldflags="-H windowsgui"
package main

import (
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Конструктор для Клиента
func NewClient() *Client {
	var c Client
	//Устанавливаем соединение с сервером
	c.SetConnection()
	//Инициализируем приложение
	c.SetApp()
	//Создаём окна
	c.Window = c.NewWindow()

	c.Window.Resize(fyne.Size{Height: 350, Width: 450})
	//Задаём указания, что делать после закрытия главного окна
	c.Window.SetCloseIntercept(func() {
		c.App.Quit()
	})

	c.ErrorWindow = c.NewWindow()

	c.ErrorWindow.Resize(fyne.Size{Height: 100, Width: 200})

	c.ErrorWindow.Hide()

	return &c
}

// Функция для установки соединения с сервером
func (c *Client) SetConnection() {
	var err error
	c.Conn, err = net.Dial("tcp", "192.168.0.105:8080")
	if err != nil {
		//Вывод ошибки
		c.ShowResponse(Response{State: "Не удалось подключиться к серверу", Error: errors.New("server connection failed")})
	}
}

// Функция для инициализации приложения
func (c *Client) SetApp() {
	c.App = app.New()
}

// Функция для создания окна
func (c *Client) NewWindow() fyne.Window {
	window := c.App.NewWindow("")
	return window
}

// Функция для получения публичного ключа от сервера
func (c *Client) GetPublicKey() {
	var (
		err      error
		buf      []byte = make([]byte, 1024)
		n        int
		jsonData []byte
		rawKey   PublicKeyData
	)

	n, err = c.Conn.Read(buf)
	if err != nil {
		//описываем ошибку
		c.ShowResponse(Response{State: "Не удалось получить данные от сервера", Error: errors.New("get data from server error")})
		return
	}

	jsonData = buf[:n]
	//Десериализируем данные
	err = json.Unmarshal(jsonData, &rawKey)
	if err != nil {
		//
		return
	}
	//Собираем публичный ключ из полученных данных
	c.PublicKey = rsa.PublicKey{N: new(big.Int).SetBytes(rawKey.N), E: rawKey.E}
}

// Функция для вывода ответов от сервера и ошибок
func (c *Client) ShowResponse(response Response) {
	var (
		State = widget.NewLabel("")
		Error = widget.NewLabel("")
	)
	content := container.NewVBox()

	if response.State != "" {
		State.SetText(fmt.Sprintf("Состояние: %s", response.State))
		content.Add(State)
	}

	if response.Error != nil {
		Error.SetText(fmt.Sprintf("Ошибка: %s", response.Error.Error()))
		content.Add(Error)
	}

	c.ErrorWindow.SetContent(content)

	c.ErrorWindow.SetCloseIntercept(func() {
		c.ErrorWindow.Hide()
	})

	c.ErrorWindow.Show()
}

func main() {
	var Client *Client = NewClient()

	Client.GetPublicKey()

	ok := Client.TryAuthWithSavedData()

	if !ok {
		Client.AuthWindow()
	} else {
		Client.MainMenu()
	}

	Client.App.Run()
}
