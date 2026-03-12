package main

import (
	"fmt"

	"github.com/joho/godotenv"
);

func main(){
	err := godotenv.Load()
    if err != nil {
        fmt.Println("Error: .env file not loaded")
		return 
    }
	
	apiRun("localhost:5000");
}

