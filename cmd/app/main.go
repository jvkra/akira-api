package main

import (
    "github.com/jvkra/akira-api/config"
)

func main() {
    _, err := config.LoadConfig()

    if err != nil {
        panic(err)
    }

    println("Loaded configuration successfully.")
}
