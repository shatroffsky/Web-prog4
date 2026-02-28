package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

// Device - структура для пристрою/показника (теги `json` вказують, як поля будуть називатися в JSON)
type Device struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Voltage int    `json:"voltage"`
	Date    string `json:"date"`
}

// Імітація бази даних у пам'яті
var (
	devices = []Device{}
	nextID  = 1
)

func devicesAPIHandler(w http.ResponseWriter, r *http.Request) {
	// Вказуємо, що наш сервер завжди повертає дані у форматі JSON
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		// GET: Повертаємо список всіх пристроїв
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(devices)

	case http.MethodPost:
		// POST: Додаємо новий пристрій
		var newDevice Device
		// Читаємо JSON з тіла запиту і записуємо в структуру newDevice
		if err := json.NewDecoder(r.Body).Decode(&newDevice); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error": "Некоректні дані"}`)
			return
		}

		// Призначаємо ID та зберігаємо
		newDevice.ID = nextID
		nextID++
		devices = append(devices, newDevice)

		w.WriteHeader(http.StatusCreated) // 201 Created
		json.NewEncoder(w).Encode(newDevice)

	case http.MethodDelete:
		// DELETE: Видаляємо пристрій за його ID (наприклад: /api/devices?id=1)
		idStr := r.URL.Query().Get("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error": "Некоректний або відсутній ID"}`)
			return
		}

		// Шукаємо пристрій і видаляємо зі зрізу (slice)
		for i, d := range devices {
			if d.ID == id {
				devices = append(devices[:i], devices[i+1:]...)
				w.WriteHeader(http.StatusOK)
				fmt.Fprint(w, `{"message": "Пристрій успішно видалено"}`)
				return
			}
		}

		w.WriteHeader(http.StatusNotFound) // 404 Not Found
		fmt.Fprint(w, `{"error": "Пристрій не знайдено"}`)

	default:
		// Якщо метод не GET, POST або DELETE
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprint(w, `{"error": "Метод не підтримується"}`)
	}
}

func main() {
	// Додамо один стартовий запис для наочності
	devices = append(devices, Device{ID: nextID, Name: "Головний щит ПЗІП", Voltage: 230, Date: "2026-02-25"})
	nextID++

	http.HandleFunc("/api/devices", devicesAPIHandler)

	log.Println("REST API сервер запущено: http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Помилка:", err)
	}
}
