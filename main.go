package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/mxnuchim/go-crud/config"
	"github.com/mxnuchim/go-crud/routes"
)

func main(){
	err:= godotenv.Load()

	if (err != nil){
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	// connect to the database
	config.ConnectDatabase()

	// create router with Gin
	r:=gin.Default()

	routes.SetupRoutes(r)

	// start the server
	r.Run(":"+ port)
	log.Println("Server is running at localhost:"+ port)

}