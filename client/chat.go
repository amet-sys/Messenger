package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Начало чата
func (c *Client) StartChatting() {
	//Инициализация сообщения
	var message Message = Message{
		ChannelName: c.Channel.Name,
		Name:        c.User.Name,
	}

	var exitFromChannel = make(chan struct{})

	c.Window.SetTitle("Чат")

	list := widget.NewList(
		// Длина списка
		func() int {
			return len(c.Messages)
		},
		// Создание template элемента
		func() fyne.CanvasObject {
			background := canvas.NewRectangle(color.NRGBA{})
			label := widget.NewLabel("template")
			return container.NewStack(background, label)
		},
		// Обновление данных элемента
		func(i widget.ListItemID, o fyne.CanvasObject) {
			if i < len(c.Messages) {
				if i%2 == 0 {
					stack := o.(*fyne.Container)
					stack.Objects[0].(*canvas.Rectangle).FillColor = HexToColor("#3B3B3B")
					stack.Objects[0].(*canvas.Rectangle).StrokeColor = HexToColor("#3B3B3B")
					stack.Objects[1].(*widget.Label).SetText(c.Messages[i])
				} else {
					stack := o.(*fyne.Container)
					stack.Objects[0].(*canvas.Rectangle).FillColor = HexToColor("#525252")
					stack.Objects[0].(*canvas.Rectangle).StrokeColor = HexToColor("#525252")
					stack.Objects[1].(*widget.Label).SetText(c.Messages[i])
				}
			}
		},
	)

	outputSystem := container.NewBorder(
		nil,
		nil,
		nil,
		nil,
		list,
	)

	//Поле ввода сообщения
	input := widget.NewEntry()
	//Кнопка отправки сообщения
	submitButton := widget.NewButton("Отправить", func() {
		//Проверяем не является ли поле с текстом пустым
		if input.Text == "" {
			return
		}
		//Если нет, сохраняем текст и отправляем сообщение
		message.Text = input.Text
		input.SetText("")
		go c.PostData(message)
	})

	//выставляем синий цвет для кнопки
	submitButton.Importance = widget.HighImportance

	inputSystem := container.NewVBox(
		input,
		submitButton,
	)

	//Кнопка выключения приложения
	offButton := widget.NewButton("Выйти", func() {
		if !c.LogoutFromChannel() {
			return
		}
		//закрываем канал, чтобы больше не слушать сообщения чата
		close(exitFromChannel)

		c.MainMenu()
	})
	//красим в красный
	offButton.Importance = widget.DangerImportance

	inputAndQuitSystem := container.NewBorder(
		nil,
		nil,
		nil,
		offButton,
		inputSystem,
	)

	//Содержимое главного окна
	content := container.NewBorder(
		nil,
		inputAndQuitSystem, //кнопки отправки сообщения и закрытия приложения + ввод сообщения внизу
		nil,
		nil,
		outputSystem, //полученные сообщения все остальное пространство
	)

	// запускаем получение сообщений с каналом для оповещения выхода из чата
	go c.GetMessages(list, exitFromChannel)

	c.Window.SetContent(content)
	c.Window.Show()
}

// Отправка сообщений
func (c *Client) PostData(message Message) {
	var err error

	//Шифруем только текст сообщения
	message.Text, err = EncryptMessage(message.Text, c.Key)
	if err != nil {
		c.ShowResponse(Response{Error: errors.New("message not posted")})
		return
	}

	jsonMess, err := json.Marshal(message) //Сериализуем сообщение
	if err != nil {
		c.ShowResponse(Response{Error: errors.New("message not posted")})
		return
	}

	_, err = c.Conn.Write(jsonMess) //Отправляем Сериализованное приложение
	if err != nil {
		c.ShowResponse(Response{Error: errors.New("message not posted")})
		return
	}
}

// Получение сообщений
func (c *Client) GetMessages(list *widget.List, exitFromChannel chan struct{}) {
	//Начальная инициализация
	var (
		buf      []byte = make([]byte, 1024)
		jsonMess []byte
		n        int
		err      error
	)

	for {
		select {
		case <-exitFromChannel:
			log.Println("Exit from channel")
			return
		default:

			//Получаем сообщения от сервера
			n, err = c.Conn.Read(buf)
			if err != nil {
				continue
			}

			jsonMess = buf[:n]
			var message Message

			//Десериализуем сообщение
			err = json.Unmarshal(jsonMess, &message)
			if err != nil {
				logoutMess := c.TryCheckServerMessage(jsonMess)
				if logoutMess != "" {
					//Обновляем UI пользователя, чтобы он увидел сообщение
					c.App.Driver().DoFromGoroutine(func() {
						c.Messages = append(c.Messages, logoutMess)
						list.Refresh()
						if length := list.Length(); length > 0 {
							list.Select(length - 1)
						}
					}, false)
				}
				continue
			}

			//Расшифровываем сообщение
			message.Text, err = DecryptMessage(message.Text, c.Key)
			if err != nil {
				//Ошибка расшифровки сообщения
				continue
			}
			log.Println(message.Text)
			//Обновляем UI пользователя, чтобы он увидел сообщение
			c.App.Driver().DoFromGoroutine(func() {
				c.Messages = append(c.Messages, fmt.Sprintf("%s : %s", message.Name, message.Text))
				list.Refresh()
				if length := list.Length(); length > 0 {
					list.Select(length - 1)
				}
			}, false)
		}
	}
}

func (c *Client) TryCheckServerMessage(message []byte) string {
	var strMessage = string(message)
	if strMessage != "" {
		return strMessage
	}
	return ""
}

// Оповещение на сервер что пользователь хочет разлогиниться
func (c *Client) LogoutFromChannel() bool {
	var (
		//Структура для передачи сообщения, что пользователь выходит из чата
		logout     = struct{ Logout bool }{Logout: true}
		err        error
		jsonLogout []byte
	)
	//Сериализуем
	jsonLogout, err = json.Marshal(logout)
	if err != nil {
		c.ShowResponse(Response{"Не удалось отключиться от канала", nil})
		return false
	}
	//Отправляем
	_, err = c.Conn.Write(jsonLogout)
	if err != nil {
		c.ShowResponse(Response{"Не удалось отключиться от канала", nil})
		return false
	}

	return true
}
