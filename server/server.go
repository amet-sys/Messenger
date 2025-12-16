package main

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"log"
	"net"
)

// Глобально иницаилизируем логгер
var logger Logger

// Конструктор сервера
func NewServer() *Server {
	var S Server

	//Иницаиализиция прослушки подключений
	S.NewListener()

	//Генерация приватного и публичного ключей
	S.GenerateKeys()

	//Устанавливаем подключение с Бд
	S.DBConnection()

	//Инициализация списка пользователей
	S.Members = make(map[string]User)

	//Инициализация списка чатов
	S.Rooms = make(map[string]*Room)

	return &S
}

// Инициализация слушателя подключений
func (s *Server) NewListener() {
	var (
		err error
	)

	s.Listener, err = net.Listen("tcp", "192.168.0.105:8080")
	if err != nil {
		logger = Logger{Level: 4, Message: fmt.Sprintf("Не удалось инициализировать Listener%s", err)}
		logger.PrintError()
		return
	}
	logger = Logger{Level: 1, Message: fmt.Sprintf("Listener инициализирован по адресу %s", s.Listener.Addr().String())}
	logger.PrintError()
}

// Отправка ключей
func (s *Server) SendKey(conn net.Conn, key rsa.PublicKey) {
	var (
		data []byte
		err  error
	)
	//Получаем данные публичного ключа для отправки клиенту
	data, err = GetPublicKeyData(key)

	if err != nil {
		logger = Logger{Level: 1, Message: fmt.Sprintf("Ключ авторизации не был отправлен пользователю: %s", err)}
		logger.PrintError()
		return
	}

	conn.Write(data)
}

// Инструкции для нового подключения
func (s *Server) NewConnection(conn net.Conn) {
	//Отправляем публичный ключ
	s.SendKey(conn, s.PublicKey)

	//Получаем данные нового пользователя
	var user User

	for {
		user = s.NewConnectedUser(conn, s.PrivateKey)

		//Проверяем авторизован ли пользователь
		if user.Authorized {
			break
		}

		go user.SendResponse("not authorized", errors.New("not authorized"))
	}

	//Отправляем ответ клиенту, что все хорошо
	go user.SendResponse("OK", nil)

	s.JoinRoom(user)
}

// Функция для подключения/создания канала
func (s *Server) JoinRoom(user User) {
	var (
		buf         []byte = make([]byte, 1024)
		n           int
		err         error
		encodedData []byte
		data        RoomRequest
	)

	//Получаем данные для подключения/создания чата
	n, err = user.Conn.Read(buf)
	if err != nil {
		logger = Logger{Level: 1, Message: fmt.Sprintf("Ошибка получения данных от пользователя: %s", err)}
		logger.PrintError()
		s.JoinRoom(user)
		return
	}

	//Дешифруем данные
	encodedData = buf[:n]

	data, err = DecodeRoomData(encodedData, s.PrivateKey)
	if err != nil {
		go user.SendResponse("Not created/connected", errors.New("not created/connected"))
		s.JoinRoom(user)
		return
	}

	var room *Room

	//Проверяем, что хочет сделать пользователь
	switch data.Operation {
	case "creating":
		//Создаем новый чат
		room = NewRoom(data.Name, data.Passsword, data.User)
		s.Rooms[room.Name] = room
		//Добавляем пользователя в список участников чата
		room.AddMember(user)

		//Включаем слушатель сообщений от пользователя
		go room.MessageListener(user)
		//Включаем проверку колличества сообщений в чате
		go room.MessageCountChecker()
		//Отправляем ответ клиенту
		go user.SendResponse("Created", nil)
	case "connecting":
		//Проверяем существует ли чат
		room, ok := s.Rooms[data.Name]
		if !ok {
			log.Println(user, room)
			go user.SendResponse("chat not defined", errors.New("chat not defined"))
			s.JoinRoom(user)
			return
		}

		//Проверяем пароль
		if data.Passsword != room.Password {
			go user.SendResponse("Wrong password", errors.New("wrong password"))
			s.JoinRoom(user)
			return
		}

		//Добавляем пользователя в чат
		room.AddMember(user)
		logger = Logger{Level: 1, Message: fmt.Sprint(room)}
		logger.PrintError()

		//Включаем прослушку сообщений от пользователя
		go room.MessageListener(user)
		//Отправляем ответ клиенту
		go user.SendResponse("Connected", nil)
	default:
		//Если операция неизвестная отправляем об этом ответ клиенту
		go user.SendResponse("Bad request", errors.New("operation not registered"))
		s.JoinRoom(user)
		return
	}

	logger = Logger{Level: 1, Message: fmt.Sprint(room)}
	logger.PrintError()
}

func main() {
	//Инициализируем сервер
	var server *Server = NewServer()

	var (
		conn net.Conn
		err  error
	)

	for {
		//Принимаем новое подключение
		conn, err = server.Listener.Accept()
		if err != nil {
			logger = Logger{Level: 1, Message: fmt.Sprintf("Не удалось принять подключение: %s", err)}
			logger.PrintError()
			return
		}

		//Включаем обработку соединения
		go server.NewConnection(conn)
	}
}
