package handlers

// TO DO:
// Реализация двух Хендлеров:
// 1) Для корневого эндпоинта "/" нужно реализовать хендлер,
// который возвращает HTML из файла index.html
// 2) Для эндпоинта "/upload" должен выполнять следущие действия:
// 1) Парсить html-форму из файла index.html
// 2) Получить файл из формы
// (не забыть его закрыть после работы с помощью defer)
// 3) Прочитать данные из файла
// 4) Передать эти данные в функцию автоопредеелния тз пакета "service"
// которую создали, чтобы получить переконвертируемую строку
// 5) Создать локальный файл. (Эта операция обычно
// не безопасна и так делать не рекомендуется.
// Обычно используются временные файлы)
// 6) Записать в локальный файл результат конвертации строки.
// Для генерации имени файла можно использовать время с помощью
// "time.Now().UTC().String()". Чтобы получить расширения файла
// нужно использовать "filepath.Ext()"
// 7)  Вернуть результат конвертации строки
// 3) Обработать возможные ошибки

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	service "github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	http.ServeFile(w, r, "index.html")
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// парсим форму (без этого файл не доступен)
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	content := string(data)

	// передаём файл функции для конвертации
	result, err := service.AutodetectAndConvert(content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// создание и работа с файлом
	fileName := time.Now().Format("20060102_150405") + filepath.Ext(header.Filename)
	outputFile, err := os.Create(fileName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer outputFile.Close()

	// генерация имени файла

	// запись в файл
	_, err = outputFile.WriteString(result)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// возврат результата клиенту
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}
