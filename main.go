package main

import (
	"encoding/json"
	"github.com/fsnotify/fsnotify"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"os"
	"sync"
)

var (
	data      interface{}
	dataMutex sync.RWMutex
	filePath  = "data.json"
)

func loadData() error {
	file, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	var newData interface{}
	if err := json.Unmarshal(file, &newData); err != nil {
		return err
	}

	dataMutex.Lock()
	data = newData
	dataMutex.Unlock()

	log.Println("Данные обновлены из файла")
	return nil
}

func watchFile() {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatalf("Ошибка при создании watcher: %v", err)
	}
	defer watcher.Close()

	if err := watcher.Add(filePath); err != nil {
		log.Fatalf("Не удалось отслеживать файл %s: %v", filePath, err)
	}

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			if event.Op&(fsnotify.Write|fsnotify.Create) != 0 {
				if err := loadData(); err != nil {
					log.Printf("Ошибка при обновлении данных: %v", err)
				}
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Printf("Ошибка watcher: %v", err)
		}
	}
}

func main() {
	if err := loadData(); err != nil {
		log.Fatalf("Ошибка при загрузке данных: %v", err)
	}

	go watchFile()

	r := gin.Default()

	r.Use(cors.Default())

	r.GET("/map_data", func(c *gin.Context) {
		dataMutex.RLock()
		defer dataMutex.RUnlock()
		c.JSON(http.StatusOK, data)
	})

	port := "8080"

	log.Printf("Сервер запущен на порту %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}
