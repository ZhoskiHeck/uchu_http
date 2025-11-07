package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// RootHandler обрабатывает корневой эндпоинт /
func RootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// Получаем текущую рабочую директорию
	wd, err := os.Getwd()
	if err != nil {
		log.Printf("Failed to get working directory: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Если мы в cmd/server, поднимаемся на два уровня вверх
	indexPath := wd
	if filepath.Base(wd) == "server" {
		indexPath = filepath.Dir(filepath.Dir(wd))
	}

	indexPath = filepath.Join(indexPath, "index.html")

	log.Printf("Ищем index.html по пути: %s", indexPath)

	// Проверяем существование файла
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		log.Printf("File index.html not found: %s", indexPath)
		http.Error(w, "File index.html not found", http.StatusInternalServerError)
		return
	}

	// Читаем и отдаем index.html
	http.ServeFile(w, r, indexPath)
}

// UploadHandler обрабатывает эндпоинт /upload
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Увеличиваем лимит для больших файлов
	err := r.ParseMultipartForm(32 << 20) // 32 MB
	if err != nil {
		log.Printf("Failed to parse form: %v", err)
		http.Error(w, "Failed to parse form", http.StatusInternalServerError)
		return
	}

	// Получаем файл из формы
	file, header, err := r.FormFile("myFile")
	if err != nil {
		log.Printf("Failed to get file: %v", err)
		http.Error(w, "Failed to get file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Проверяем размер файла
	if header.Size > 10<<20 { // 10 MB
		http.Error(w, "File too large", http.StatusBadRequest)
		return
	}

	// Читаем данные из файла
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		log.Printf("Failed to read file: %v", err)
		http.Error(w, "Failed to read file", http.StatusInternalServerError)
		return
	}

	input := string(fileBytes)

	// Сохраняем исходный текст для ответа
	originalText := input

	// Конвертируем данные
	result, err := service.AutoConvert(input)
	if err != nil {
		log.Printf("Conversion failed: %v", err)
		http.Error(w, "Conversion failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Создаем папку для результатов, если её нет
	if err := os.MkdirAll("results", 0755); err != nil {
		log.Printf("Failed to create results directory: %v", err)
		http.Error(w, "Failed to create results directory", http.StatusInternalServerError)
		return
	}

	// Создаем файл с безопасным именем
	timestamp := time.Now().UTC().Format("2006-01-02_15-04-05")
	originalExt := filepath.Ext(header.Filename)
	filename := "results/result_" + timestamp + originalExt

	outputFile, err := os.Create(filename)
	if err != nil {
		log.Printf("Failed to create file: %v", err)
		http.Error(w, "Failed to create file", http.StatusInternalServerError)
		return
	}
	defer outputFile.Close()

	// Записываем результат в файл
	_, err = outputFile.WriteString(result)
	if err != nil {
		log.Printf("Failed to write file: %v", err)
		http.Error(w, "Failed to write file", http.StatusInternalServerError)
		return
	}

	// Возвращаем результат клиенту
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	// Добавляем исходный текст
	response := "Conversion result:\n\n" + result + "\n\n" + originalText + "\n\nFile saved as: " + filename
	w.Write([]byte(response))
}
