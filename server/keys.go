package main

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
)

// Генерация новых ключей
func (k *Keys) GenerateKeys() {
	var (
		err    error
		logger Logger
	)

	//Генерируем приватных ключ
	k.PrivateKey, err = rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		logger = Logger{Level: 4, Message: fmt.Sprintf("Не удалось сгенерировать приватный ключ: %s", err)}
		logger.PrintError()
		return
	}

	//Получаем публичный ключ
	k.PublicKey = k.PrivateKey.PublicKey
}

// Получение сериализованных данных публичного ключа
func GetPublicKeyData(key rsa.PublicKey) ([]byte, error) {
	//Создаем структуру с данными для формирования ключа
	var keyData KeyData = KeyData{N: key.N.Bytes(), E: key.E}

	var (
		jsonKey []byte
		err     error
	)

	//Сериализуем данные
	jsonKey, err = json.Marshal(keyData)
	if err != nil {
		logger = Logger{Level: 1, Message: fmt.Sprintf("Не удалось сериализовать публичный ключ: %s", err)}
		logger.PrintError()
		return nil, err
	}

	return jsonKey, nil
}
