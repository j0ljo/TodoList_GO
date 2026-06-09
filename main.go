package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// single Task definition
// BUG 1: struct was named "Tasks" (plural) but used as "Task" everywhere below — renamed to Task
type Task struct {
	ID   int    `json:"id"`
	Text string `json:"text"` // BUG 2: json tag was "Text" (capital) — inconsistent, fixed to "text"
	Done bool   `json:"done"`
}

// collection of tasks definition
type TodoList struct {
	Tasks  []Task `json:"tasks"`
	nextID int
}

// json file to hold our tasks
const dataFile = "todos.json"

// load data from json file
// BUG 3: receiver was "*Todolist" (lowercase l) — Go is case-sensitive, must be "*TodoList"
func (t *TodoList) Load() {
	data, err := os.ReadFile(dataFile)
	if err != nil {
		return // file doesn't exist
	}
	json.Unmarshal(data, &t.Tasks)
	// Set nextID to max ID + 1
	for _, task := range t.Tasks {
		// BUG 4: "task, ID" (comma) is a multi-value assignment, not field access — must be "task.ID" (dot)
		if task.ID >= t.nextID {
			t.nextID = task.ID + 1
		}
	}
}

// Save() function
// BUG 5: receiver was "*Todolist" — fixed to "*TodoList"
func (t *TodoList) Save() {
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		fmt.Println("Error saving:", err)
		return
	}
	os.WriteFile(dataFile, data, 0644)
}

// Add() - create task
func (t *TodoList) Add(text string) {
	task := Task{ID: t.nextID, Text: text, Done: false}
	t.nextID++
	t.Tasks = append(t.Tasks, task)
	// BUG 6: "t.save()" — Go is case-sensitive, method is "Save" not "save"
	t.Save()
	// BUG 7: "&d" is not a valid format verb — must be "%d" for integers
	fmt.Printf("Added: \"%s\" (ID: %d)\n", task.Text, task.ID)
}

// List() - show all tasks
// BUG 8: receiver was "*Todolist" — fixed to "*TodoList"
func (t *TodoList) List() {
	if len(t.Tasks) == 0 {
		fmt.Println("No tasks yet! Add one with: add <task>")
		return
	}
	fmt.Println("\n Your To-Do List:")
	fmt.Println(strings.Repeat("-", 40))
	for _, task := range t.Tasks {
		status := "[ ]"
		if task.Done {
			status = "[✔]"
		}
		fmt.Printf("  %s #%d: %s\n", status, task.ID, task.Text)
	}
	fmt.Println(strings.Repeat("-", 40))
	done := 0
	for _, task := range t.Tasks {
		if task.Done {
			done++
		}
	}
	fmt.Printf("  %d/%d tasks completed\n\n", done, len(t.Tasks))
}

// Complete marks a task as done by ID
// BUG 9: receiver was "*Todolist" — fixed to "*TodoList"
func (t *TodoList) Complete(id int) {
	for i, task := range t.Tasks {
		if task.ID == id {
			if task.Done {
				// BUG 10: "$%d" mixes shell-style "$" with Go's "%d" — use "%d" only
				fmt.Printf("Task #%d is already done!\n", id)
				return
			}
			t.Tasks[i].Done = true
			t.Save()
			fmt.Printf("Completed: \"%s\"\n", task.Text)
			return
		}
	}
	fmt.Printf("No task found with ID %d\n", id)
}

// Delete removes a task by ID
func (t *TodoList) Delete(id int) {
	for i, task := range t.Tasks {
		if task.ID == id {
			t.Tasks = append(t.Tasks[:i], t.Tasks[i+1:]...)
			// BUG 11: closing brace "}" was misplaced — t.Save() and return were OUTSIDE the if block
			t.Save()
			fmt.Printf("Deleted: \"%s\"\n", task.Text)
			return
		}
	}
	fmt.Printf("No task found with ID %d\n", id)
}

// Clear removes all completed tasks
func (t *TodoList) Clear() {
	before := len(t.Tasks)
	remaining := t.Tasks[:0]
	for _, task := range t.Tasks {
		if !task.Done {
			remaining = append(remaining, task)
		}
	}
	t.Tasks = remaining
	// BUG 12: variable declared as "remove" but used as "removed" on the next line
	removed := before - len(t.Tasks)
	t.Save()
	fmt.Printf("Removed %d completed task(s)\n", removed)
}

// Help function
func printHelp() {
	fmt.Println(`
  🐱 Todo App - Commands:
  list            Show all tasks
  add <text>      Add a new task
  done <id>       Mark a task as completed
  delete <id>     Delete a task
  clear           Remove all completed tasks
  help            Show this help message
  exit            Quit this App
	`)
}

func main() {
	// BUG 13: "&Todolist{}" — wrong case, must be "&TodoList{}"
	list := &TodoList{}
	list.Load()
	fmt.Println("🐱 Todo App! Type 'help' for commands")

	// take input from command line
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		// BUG 14: "if != scanner.Scan()" — missing the "!" negation target; must be "if !scanner.Scan()"
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		parts := strings.SplitN(input, " ", 2)
		command := strings.ToLower(parts[0])
		// BUG 15: "args = """ — variable never declared; must use ":=" for short declaration
		args := ""
		if len(parts) > 1 {
			// BUG 16: "part[1]" — variable is named "parts" (plural), not "part"
			args = strings.TrimSpace(parts[1])
		}

		// Switch cases
		switch command {
		case "list":
			list.List()

		case "add":
			if args == "" {
				fmt.Println("Usage: add <task text>")
			} else {
				list.Add(args)
			}

		case "done", "complete":
			id, err := strconv.Atoi(args)
			if err != nil {
				fmt.Println("Usage: done <id>")
			} else {
				list.Complete(id)
			}

		case "delete", "del", "remove":
			id, err := strconv.Atoi(args)
			if err != nil {
				fmt.Println("Usage: delete <id>")
			} else {
				list.Delete(id)
			}

		case "clear":
			list.Clear()

		case "help", "h", "?":
			printHelp()

		case "exit", "quit", "q":
			fmt.Println("🐱 Goodbye!")
			return

		default:
			// BUG 17: "commands" (plural) — variable is named "command" (singular)
			fmt.Printf("Unknown command: %q - type 'help' for options\n", command)
		}
	}
}