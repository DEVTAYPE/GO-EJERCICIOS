package main

import "fmt"

type TTodo struct {
	TodoID     int
	TodoName   string
	TodoDesc   string
	TodoStatus bool
}

func newTodo(todos []TTodo, newTodo TTodo) []TTodo {
	latestIdx := 1
	if len(todos) > 0 {
		lastItem := todos[len(todos)-1]
		if lastItem.TodoID > 0 {
			latestIdx = lastItem.TodoID + 1
		}
	}
	newTodo.TodoID = latestIdx
	return append(todos, newTodo)
}

func listTodos(todos []TTodo) {
	fmt.Println("=====Lista tareas=====")
	for idx, item := range todos {
		statusStr := "pendiente"
		if item.TodoStatus {
			statusStr = "completado"
		}
		fmt.Printf("Tarea %d - ID: %d - Nombre: %v - Desc: %v - estado: %v\n", idx+1, item.TodoID, item.TodoName, item.TodoDesc, statusStr)
	}
	fmt.Println("=====Fin tareas=====")
}

func markCompleted(todos []TTodo, taskId int) []TTodo {
	idxItem := -1
	for idx, item := range todos {
		if item.TodoID == taskId {
			idxItem = idx
			break
		}
	}
	if idxItem >= 0 {
		todos[idxItem].TodoStatus = true
	}
	return todos
}

func main() {
	myTodos := []TTodo{}
	myTodos = newTodo(myTodos, TTodo{TodoName: "Tarea 1", TodoDesc: "task"})
	myTodos = newTodo(myTodos, TTodo{TodoName: "Tarea 2", TodoDesc: "task"})

	listTodos(myTodos)
	myTodos = markCompleted(myTodos, 1)
	listTodos(myTodos)
}
