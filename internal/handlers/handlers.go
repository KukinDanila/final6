package handlers

import (
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(logger *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	}
}

func UploadHandler(logger *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			logger.Printf("ошибка парсинга формы: %v", err)
			http.Error(w, "ошибка парсинга формы", http.StatusInternalServerError)
			return
		}

		var file multipart.File
		var header *multipart.FileHeader
		var err error

		if r.MultipartForm != nil && len(r.MultipartForm.File) > 0 {
			for _, files := range r.MultipartForm.File {
				if len(files) > 0 {
					header = files[0]
					file, err = files[0].Open()
					break
				}
			}
		}

		if err != nil || file == nil {
			logger.Printf("ошибка получения файла из формы: %v", err)
			http.Error(w, "ошибка получения файла", http.StatusInternalServerError)
			return
		}
		defer file.Close()

		data, err := io.ReadAll(file)
		if err != nil {
			logger.Printf("ошибка чтения файла: %v", err)
			http.Error(w, "ошибка чтения файла", http.StatusInternalServerError)
			return
		}

		result, err := service.Convert(string(data))
		if err != nil {
			logger.Printf("ошибка конвертации: %v", err)
			http.Error(w, fmt.Sprintf("ошибка конвертации: %v", err), http.StatusInternalServerError)
			return
		}

		ext := filepath.Ext(header.Filename)
		outputName := time.Now().UTC().String() + ext

		outputFile, err := os.Create(outputName)
		if err != nil {
			logger.Printf("ошибка создания файла: %v", err)
			http.Error(w, "ошибка создания выходного файла", http.StatusInternalServerError)
			return
		}
		defer outputFile.Close()

		if _, err = outputFile.WriteString(result); err != nil {
			logger.Printf("ошибка записи в файл: %v", err)
			http.Error(w, "ошибка записи результата", http.StatusInternalServerError)
			return
		}

		logger.Printf("файл успешно конвертирован, результат сохранён в: %s", outputName)

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, result)
	}
}
