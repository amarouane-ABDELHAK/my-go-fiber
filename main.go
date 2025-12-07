package main

import (
	"log"
	"my-go-fiber/routes"

	_ "github.com/joho/godotenv/autoload"
)

func main() {


	app := routes.New()
	log.Fatal(app.Listen(":3000"))
}
