package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

// Шифрование данных с помощью публичного ключа сервера
func EncodeData(data AuthorizationData, key *rsa.PublicKey) []byte {
	var (
		jsonData []byte
		err      error
	)
	//Сериализуем данные
	jsonData, err = json.Marshal(data)
	if err != nil {
		return nil
	}
	//Шифруем с помощью публичного ключа
	encryptedData, err := rsa.EncryptOAEP(
		sha256.New(),
		rand.Reader,
		key,
		jsonData,
		nil,
	)

	if err != nil {
		return nil
	}

	return encryptedData
}

// Парсинг данных для авторизации из json файла(если есть)
func ParseSavedData() (AuthorizationData, error) {
	//открываем файл
	file, err := os.Open("user.json")
	if err != nil {
		//Обработка ошибки
		return AuthorizationData{}, errors.New("file undefined")
	}
	defer file.Close()

	var (
		data     AuthorizationData
		buf      []byte = make([]byte, 1024)
		jsonData []byte
		n        int
	)

	//читаем файл в буфер
	n, err = file.Read(buf)
	if err != nil {
		log.Println(err)
	}

	jsonData = buf[:n]

	//Десериализуем данные
	err = json.Unmarshal(jsonData, &data)
	if err != nil {

	}

	return data, nil
}

// Сохранение данных  в json файл
func SaveData(data AuthorizationData) {
	//Создаём файл
	file, err := os.Create("user.json")
	if err != nil {
		//Обрабатываем ошибку
		return
	}

	defer file.Close()

	//Меняем тип аутентификации
	data.Type = "auto_auth"

	//Сериализуем данные
	jsonData, _ := json.Marshal(data)

	//Сохраняем в файл
	file.Write(jsonData)
}

// Перевод hex цветов в RGBA
func HexToColor(hex string) color.Color {
	var red, green, blue int64
	//Убираем решетку в начале
	hex = strings.ReplaceAll(hex, "#", "")

	//Парсим значение для каждого из трёх цветов
	red, _ = strconv.ParseInt(hex[:2], 16, 64)
	green, _ = strconv.ParseInt(hex[2:4], 16, 64)
	blue, _ = strconv.ParseInt(hex[4:], 16, 64)

	//Составляем цвет
	color := color.NRGBA{
		R: uint8(red),
		G: uint8(green),
		B: uint8(blue),
		A: 255,
	}

	return color
}

// Шифрование сообщений
func EncryptMessage(message string, key [32]byte) (string, error) {
	// Создаем блок шифрования
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", fmt.Errorf("ошибка создания шифра: %v", err)
	}

	// Создаем GCM режим (обеспечивает безопасность)
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("ошибка создания режима шифрования: %v", err)
	}

	// Создаем случайный nonce (как "соль")
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("ошибка генерации nonce: %v", err)
	}

	//  Шифруем текст
	encrypted := gcm.Seal(nonce, nonce, []byte(message), nil)

	// Превращаем в строку для удобства
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

func DecryptMessage(message string, key [32]byte) (string, error) {
	// Превращаем строку обратно в байты
	data, err := base64.StdEncoding.DecodeString(message)
	if err != nil {
		return "", fmt.Errorf("ошибка декодирования: %v", err)
	}

	// Создаем блок шифрования
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", fmt.Errorf("ошибка создания шифра: %v", err)
	}

	// Создаем GCM режим
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("ошибка создания режима шифрования: %v", err)
	}

	// Извлекаем nonce
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("неверные данные")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]

	// Расшифровываем
	decrypted, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("ошибка расшифровки: %v", err)
	}

	return string(decrypted), nil
}

// Хэширование паролей
func HashPassword(password string) string {
	hasher := sha256.New()
	hasher.Write([]byte(password))

	hashedPasswd := hex.EncodeToString(hasher.Sum(nil))
	return hashedPasswd
}
