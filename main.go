package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	var args = os.Args[1:]
	var action = args[0]
	var filepath = "data.txt"

	var file, err = getFile(filepath)
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	switch action {
	case "add":
		fmt.Println("Nome do seu arquivo:", args[1])

		_, err = file.WriteString("- " + args[1])
		if err != nil {
			log.Fatal(err)
		}

	case "list":
		fmt.Println("Lendo arquivo")

		data, err := os.ReadFile(filepath)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("\n" + string(data))

	default:
		fmt.Println("Seu imbecíl!")
	}
}

func getFile(filepath string) (*os.File, error) {
	file, err := os.OpenFile(filepath, os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		return nil, fmt.Errorf("Erro brutal ao criar o arquivo")
	}

	return file, nil
}
