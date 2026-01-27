package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)


type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func loadTasks() ([]Task, error) {
	file, err := os.ReadFile("tasks.json")
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
		return nil, err
	}

	var tasks []Task
	err = json.Unmarshal(file, &tasks)
	return tasks, err
}

func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile("tasks.json", data, 0644)
}

func listTasks(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("No tasks found ✅")
		return
	}

	for _, task := range tasks {
		status := "❌"
		if task.Completed {
			status = "✅"
		}
		fmt.Printf("[%s] %d: %s\n", status, task.ID, task.Title)
	}
}

func addTask(tasks []Task, title string) []Task {
	id := 1
	if len(tasks) > 0 {
		id = tasks[len(tasks)-1].ID + 1
	}

	task := Task{
		ID:        id,
		Title:     title,
		Completed: false,
	}
	return append(tasks, task)
}

func deleteTask(tasks []Task, id int) []Task {
	var updated []Task
	for _, task := range tasks {
		if task.ID != id {
			updated = append(updated, task)
		}
	}
	return updated
}

func updateTask(tasks []Task, id int, newTitle string) {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Title = newTitle
			return
		}
	}
}

func completeTask(tasks []Task, id int) {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Completed = true
			return
		}
	}
}

func main() {
	tasks, _ := loadTasks()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n--- TODO LIST ---")
		fmt.Println("1. Show tasks")
		fmt.Println("2. Add task")
		fmt.Println("3. Delete task")
		fmt.Println("4. Update task")
		fmt.Println("5. Mark task complete")
		fmt.Println("6. Exit")
		fmt.Print("Choose option: ")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			listTasks(tasks)

		case 2:
			fmt.Print("Enter task title: ")
			title, _ := reader.ReadString('\n')
			title = strings.TrimSpace(title)
			tasks = addTask(tasks, title)
			saveTasks(tasks)

		case 3:
			fmt.Print("Enter task ID: ")
			var id int
			fmt.Scan(&id)
			tasks = deleteTask(tasks, id)
			saveTasks(tasks)

		case 4:
			fmt.Print("Enter task ID: ")
			var id int
			fmt.Scan(&id)
			fmt.Print("Enter new title: ")
			title, _ := reader.ReadString('\n')
			title = strings.TrimSpace(title)
			updateTask(tasks, id, title)
			saveTasks(tasks)

		case 5:
			fmt.Print("Enter task ID: ")
			var id int
			fmt.Scan(&id)
			completeTask(tasks, id)
			saveTasks(tasks)

		case 6:
			fmt.Println("Goodbye 👋")
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
