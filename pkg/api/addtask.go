package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"todo-app/pkg/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var task db.Task
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&task); err != nil {
		writeJSONError(w, "Ошибка разбора JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJSONError(w, "Не указан заголовок задачи", http.StatusBadRequest)
		return
	}

	if err := processTaskDate(&task); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSONError(w, "Ошибка при добавлении задачи в БД: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"id": fmt.Sprintf("%d", id),
	}
	writeJSON(w, response, http.StatusOK)
}

func processTaskDate(task *db.Task) error {
	now := time.Now()
	today := now.Format(dateFormat)

	if task.Date == "" || task.Date == "today" {
		task.Date = today
	}

	parsedDate, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("некорректный формат даты: %s", task.Date)
	}

	isToday := isEqual(parsedDate, now)

	if task.Repeat != "" {
		nextDate, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("некорректное правило повторения: %s", err.Error())
		}

		if IsBefore(parsedDate, now) && !isToday {
			task.Date = nextDate
		}
	} else {
		if IsBefore(parsedDate, now) && !isToday {
			task.Date = today
		}
	}

	return nil
}

func writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func writeJSONError(w http.ResponseWriter, message string, statusCode int) {
	response := map[string]interface{}{
		"error": message,
	}
	writeJSON(w, response, statusCode)
}
