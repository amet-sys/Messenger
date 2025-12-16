package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
)

// Декодирование и десериализация данных для аутентификации
func DecodeAuthData(encodedData []byte, privateKey *rsa.PrivateKey) (AuthorizationData, error) {
	var (
		jsonData []byte
		err      error
		data     AuthorizationData
	)

	//Декодируем с помощью приватного ключа
	jsonData, err = rsa.DecryptOAEP(
		sha256.New(),
		rand.Reader,
		privateKey,
		encodedData,
		nil,
	)
	if err != nil {
		logger = Logger{Level: 3, Message: fmt.Sprintf("Ошибка дешифрования данных: %s", err)}
		logger.PrintError()
		return AuthorizationData{}, errors.New(logger.Message)
	}

	//Десериализуем раскодированные данные
	err = json.Unmarshal(jsonData, &data)
	if err != nil {
		logger = Logger{Level: 3, Message: fmt.Sprintf("Ошибка десериализации данных: %s", err)}
		logger.PrintError()
		return AuthorizationData{}, errors.New(logger.Message)
	}

	//Отправляем данные
	return data, nil
}

// Декодирование и десериализация данных для чата
func DecodeRoomData(encodedData []byte, privateKey *rsa.PrivateKey) (RoomRequest, error) {
	var (
		jsonData []byte
		err      error
		data     RoomRequest
	)

	//Декодирование с помощью приватного ключа сервера
	jsonData, err = rsa.DecryptOAEP(
		sha256.New(),
		rand.Reader,
		privateKey,
		encodedData,
		nil,
	)
	if err != nil {
		logger = Logger{Level: 3, Message: fmt.Sprintf("Ошибка дешифрования данных: %s", err)}
		logger.PrintError()
		return RoomRequest{}, errors.New(logger.Message)
	}

	//Десериализация раскодированных ыданных
	err = json.Unmarshal(jsonData, &data)
	if err != nil {
		logger = Logger{Level: 3, Message: fmt.Sprintf("Ошибка десериализации данных: %s", err)}
		logger.PrintError()
		return RoomRequest{}, errors.New(logger.Message)
	}

	return data, nil
}

// Отправка ответного сообщения
func SendResponse(State string, err error, conn net.Conn) {
	//Формируем сообщение
	var response Response = Response{State: State, Error: err}
	//Сериализуем
	jsonResponse, _ := json.Marshal(response)
	//Отправляем
	conn.Write(jsonResponse)
}
