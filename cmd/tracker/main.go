package main

import (
	"fmt"
	"go-learning/internal/task"
)

func main() {
	store := task.NewMemoryStore()
	svc := task.NewService(store)

	svc.Add("Learn Basics of Golang")
	svc.Add("Learn Basics of Java")
	svc.Add("Learn Basics of Python")
	svc.Add("Learn Basics of C")
	svc.Complete(1)

	svc.Delete(4)

	list, err := svc.List()
	if err != nil {
		fmt.Println("list error:", err)
		return
	}
	fmt.Println("-- Tasks List --")
	for i := range len(list) {
		fmt.Println(list[i])
	}
}
