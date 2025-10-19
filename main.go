package main

import (
	"fmt"
	"net/http"

	authcontroller "github.com/jeypc/go-auth/controllers"
)

func main() {
	http.HandleFunc("/", authcontroller.Index)
	http.HandleFunc("/login", authcontroller.Login)


	fmt.Println("Server jalan di: http://localhost:3000")
	http.ListenAndServe(":3000", nil)

}
