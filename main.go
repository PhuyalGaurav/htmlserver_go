package main

import (
	"flag"
	"fmt"
	"net/http"
	"time"

	"github.com/phuyalgaurav/htmlserver_go/internals/app"
	"github.com/phuyalgaurav/htmlserver_go/internals/routes"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	var port int
	flag.IntVar(&port, "port", 8080, "Go server port")
	flag.Parse()
	app, err := app.NewApplication()
	check(err)
	r := routes.NewRouter(app)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      r,
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
	err = server.ListenAndServe()
	check(err)
}
