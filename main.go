package main

import (
	"fmt"
	"time"
)

type User struct {
	ID        int
	Username  string
	Email     string
	IsActive  bool
	CreatedAt time.Time
}

func main() {
	var numbers [5]int = [5]int{1, 2, 3, 4, 5}

	dynamicSlice := []string{"Go", "Python", "Rust"}
	preAllocatedSlice := make([]int, 0, 10)
	preAllocatedSlice = append(preAllocatedSlice, 100, 200)

	userRoles := map[string]int{
		"admin":   1,
		"editor":  2,
		"support": 3,
	}

	existsValue, ok := userRoles["admin"]
	if ok {
		fmt.Printf("Admin role ID: %d\n", existsValue)
	}

	currentUser := User{
		ID:        1,
		Username:  "suhrob_dev",
		Email:     "dev@example.com",
		IsActive:  true,
		CreatedAt: time.Now(),
	}

	count := 42
	var pointerToCount *int = &count

	messageChan := make(chan string)
	go func() {
		messageChan <- "Async message from goroutine"
	}()

	var genericData interface{}
	genericData = "Any type can be stored here"

	fmt.Println("Array:", numbers)
	fmt.Println("Slice:", dynamicSlice)
	fmt.Println("Map:", userRoles)
	fmt.Println("Struct:", currentUser)
	fmt.Println("Pointer value:", *pointerToCount)
	fmt.Println("Channel:", <-messageChan)
	fmt.Println("Interface:", genericData)
}
