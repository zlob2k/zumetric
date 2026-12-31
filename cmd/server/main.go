package main

//curl -i -X POST http://127.0.0.1:8080/update/gauge/nam/1.34 -H "Content-Type: text/plain"
//curl -L -i -X POST http://127.0.0.1:8080/update/gauge/nam/1.34 -H "Content-Type: text/plain"

import (
	"fmt"

	app "github.com/zlob2k/zumetric/internal/app"
)

func main() {
	app.NewContext().WebServer().Start()
	fmt.Println("")
}
