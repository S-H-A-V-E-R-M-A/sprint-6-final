package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// хендлер для эндпоинта /
func BaseHandler(res http.ResponseWriter, req *http.Request) {
	data, err := os.ReadFile("index.html") //беру данные из файла index.html
	if err != nil {                        // обрабатываю возможную ошибку
		http.Error(res, "ошибка чтения файла", http.StatusInternalServerError)
		return
	}
	// записываю в заголовок данные
	res.Header().Set("Content-Type", "text/html; charset=utf-8")
	// записываю данные в тело ответа
	res.Write(data)
}

// хендлер для эндпоинта /upload
func UploadHandler(res http.ResponseWriter, req *http.Request) {
	// парсинг форму и вывод ошибки при косяке
	if err := req.ParseMultipartForm(10 << 20); err != nil {
		http.Error(res, "ошибка парсинга", http.StatusInternalServerError)
		return
	}

	// получаю файл из формы, обработка возможной ошибки
	file, header, err := req.FormFile("myFile")
	if err != nil {
		http.Error(res, "ошибка при получении файла", http.StatusInternalServerError)
		return
	}
	defer file.Close() // закрываю файл

	// читаю полученный даные из файла, обрабатываю возможную ошибку
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(res, "ошибка при чтении файла", http.StatusInternalServerError)
		return
	}

	// конвертирую файл через функцию из пакета service, обработка ошибки
	result, err := service.MorseConverter(string(data))
	if err != nil {
		http.Error(res, "ошибка конвертирования файла", http.StatusInternalServerError)
		return
	}

	// делю локальный файл с уникальным именем + обработка ошибки
	//dst, err := os.Create(time.Now().UTC().String() + filepath.Ext(header.Filename))

	// выдает ошибки изза :, так как time.Now().UTC().String() генерит их между ч:м:с
	// поэтому костыль для тестов на винде
	dst, err := os.Create(time.Now().UTC().Format("2006-01-02_15-04-05.000000000") + filepath.Ext(header.Filename))

	if err != nil {
		http.Error(res, "ошибка при создании файла", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// пишу в файл что получилось после конвертации + обработка ошибки
	if _, err := io.Copy(dst, strings.NewReader(result)); err != nil {
		http.Error(res, "ошибка при записи файла", http.StatusInternalServerError)
		return
	}

	// отдаю результат
	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
	res.Write([]byte(result))
}
