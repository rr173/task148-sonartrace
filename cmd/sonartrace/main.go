package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"example.com/task148/sonartrace/internal/config"
	"example.com/task148/sonartrace/internal/httpapi"
	"example.com/task148/sonartrace/internal/smoke"
	"example.com/task148/sonartrace/internal/store"
	"example.com/task148/sonartrace/internal/track"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--smoke-test" {
		if err := smoke.Run(context.Background()); err != nil {
			log.Fatal(err)
		}
		fmt.Println("smoke test passed")
		return
	}
	c, err := config.Parse(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	data, err := store.Open(c.Database)
	if err != nil {
		log.Fatal(err)
	}
	defer data.Close()
	engine := track.NewEngine(data)
	if err := engine.Recover(context.Background()); err != nil {
		log.Fatal(err)
	}
	api := httpapi.New(data, engine, c.Version)
	server := &http.Server{Addr: c.Address, Handler: api.Handler()}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() { <-stop; _ = server.Shutdown(context.Background()) }()
	log.Printf("sonartrace listening on %s", c.Address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

var _ = flag.ErrHelp
