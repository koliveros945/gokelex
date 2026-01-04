package main

import (
	"fmt"
	"log"

	"kelex/greetings"
)

func main() {
	log.SetPrefix("Greetings: ")
	log.SetFlags(0)

	names := []string{"Gladys", "Samanatha", "Darrin"}

	messages, err := greetings.Hellos(names)

	if err != nil {
		log.Fatal("Error")
	}

	fmt.Println(messages)
}
