package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
)

func colorize(text string, color string) string {
	return color + text + ColorReset
}
func colorPriority(priority string) string {
	switch priority {
	case "high":
		return colorize("HIGH", ColorRed)
	case "medium":
		return colorize("MEDIUM", ColorYellow)
	case "low":
		return colorize("LOW", ColorBlue)
	default:
		return strings.ToUpper(priority)
	}
}

type Task struct {
	Text     string `json:"text"`
	Done     bool   `json:"done"`
	Priority string `json:"priority"`
	Due      string `json:"due,omitempty"`
}

func validateDue(due string) error {
	_, err := time.Parse("2006-01-02", due)
	return err
}

func isOverdue(task Task) bool {
	if task.Done || task.Due == "" {
		return false
	}

	dueDate, err := time.Parse("2006-01-02", task.Due)
	if err != nil {
		return false
	}

	today, _ := time.Parse("2006-01-02",
		time.Now().Format("2006-01-02"))

	return dueDate.Before(today)
}
func getTasksPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(home, ".gotodo")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "tasks.json"), nil
}
func saveTasks(tasks []Task) error {
	path, err := getTasksPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}
func loadTasks() ([]Task, error) {
	path, err := getTasksPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return []Task{}, nil
	}

	if err != nil {
		return nil, err
	}

	var tasks []Task

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Укажите команду: add, list, done, rm, clear")
		return
	}

	tasks, err := loadTasks()
	if err != nil {
		fmt.Println("Ошибка загрузки задач:", err)
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Укажите текст задачи")
			return
		}

		priority := "medium"
		due := ""
		words := []string{}

		for i := 2; i < len(os.Args); i++ {
			switch os.Args[i] {
			case "--priority":
				if i+1 >= len(os.Args) {
					fmt.Println("Укажите значение приоритета")
					return
				}

				priority = os.Args[i+1]
				i++

			case "--due":
				if i+1 >= len(os.Args) {
					fmt.Println("Укажите срок выполнения")
					return
				}

				due = os.Args[i+1]

				if err := validateDue(due); err != nil {
					fmt.Println("Ошибка: укажите корректную дату в формате YYYY-MM-DD")
					return
				}

				i++

			default:
				words = append(words, os.Args[i])
			}
		}
		if priority != "low" && priority != "medium" && priority != "high" {
			fmt.Println("Ошибка: приоритет должен быть low, medium или high")
			return
		}
		task := strings.Join(words, " ")

		if strings.TrimSpace(task) == "" {
			fmt.Println("Укажите текст задачи")
			return
		}

		newTask := Task{
			Text:     task,
			Done:     false,
			Priority: priority,
			Due:      due,
		}

		tasks = append(tasks, newTask)
		if err := saveTasks(tasks); err != nil {
			fmt.Println("Ошибка сохранения:", err)
			return
		}

		fmt.Println("Задача добавлена:", task)
		fmt.Println("Всего задач:", len(tasks))

	case "list":
		filter := "all"
		if len(os.Args) > 2 {
			if os.Args[2] != "--filter" || len(os.Args) != 4 {
				fmt.Println("Использование: list --filter значение")
				return
			}

			filter = os.Args[3]
		}
		switch filter {
		case "all", "done", "pending", "high", "medium", "low", "overdue":
		default:
			fmt.Println("Ошибка: неизвестный фильтр")
			return
		}
		if len(tasks) == 0 {
			fmt.Println("Список задач пуст")
			return
		}

		fmt.Println("Список задач:")
		count := 0

		for i, task := range tasks {
			switch filter {
			case "done":
				if !task.Done {
					continue
				}

			case "pending":
				if task.Done {
					continue
				}

			case "high", "medium", "low":
				if task.Priority != filter {
					continue
				}

			case "overdue":
				if !isOverdue(task) {
					continue
				}
			}
			status := "[ ]"

			if task.Done {
				status = colorize("[✓]", ColorGreen)
			}

			dueInfo := ""

			if task.Due != "" {
				dueInfo = " Срок: " + task.Due
			}

			if isOverdue(task) {
				dueInfo += " " + colorize("[ПРОСРОЧЕНО]", ColorRed)
			}

			fmt.Printf("%d. %s %s [%s]%s\n",
				i+1,
				status,
				task.Text,
				colorPriority(task.Priority),
				dueInfo,
			)
			count++
		}
		if count == 0 {
			fmt.Println("Нет задач, соответствующих фильтру")
		}
	case "done":
		if len(os.Args) < 3 {
			fmt.Println("Укажите номер задачи")
			return
		}

		number, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Номер задачи должен быть числом")
			return
		}

		if number < 1 || number > len(tasks) {
			fmt.Println("Задачи с таким номером нет")
			return
		}

		tasks[number-1].Done = true

		if err := saveTasks(tasks); err != nil {
			fmt.Println("Ошибка сохранения:", err)
			return
		}

		fmt.Println("Задача выполнена:", tasks[number-1].Text)

	case "rm":
		if len(os.Args) < 3 {
			fmt.Println("Укажите номер задачи для удаления")
			return
		}

		number, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Номер задачи должен быть числом")
			return
		}

		if number < 1 || number > len(tasks) {
			fmt.Println("Задачи с таким номером нет")
			return
		}
		deletedTask := tasks[number-1]

		tasks = append(tasks[:number-1], tasks[number:]...)

		if err := saveTasks(tasks); err != nil {
			fmt.Println("Ошибка сохранения:", err)
			return
		}

		fmt.Println("Задача удалена:", deletedTask.Text)

	case "clear":
		if len(tasks) == 0 {
			fmt.Println("Список задач уже пуст")
			return
		}

		fmt.Print("Вы действительно хотите удалить все задачи? (yes/no): ")

		var answer string
		_, err := fmt.Scanln(&answer)
		if err != nil {
			fmt.Println("Ошибка ввода:", err)
			return
		}

		if answer != "yes" {
			fmt.Println("Очистка отменена")
			return
		}

		tasks = []Task{}

		if err := saveTasks(tasks); err != nil {
			fmt.Println("Ошибка очистки задач:", err)
			return
		}

		fmt.Println("Все задачи удалены")

	default:
		fmt.Println("Неизвестная команда:", command)
	}
}
