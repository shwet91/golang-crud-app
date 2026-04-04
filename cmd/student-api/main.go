package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shwet91/student-api/internal/config"
	student "github.com/shwet91/student-api/internal/http/handlers"
	"github.com/shwet91/student-api/internal/storage/sqlite"
)

func main() {
	// fmt.Println("Welcome to stucdent apis")
	// load config
	cfg := config.MustLoad()
	// database setup

	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("Storage initialized", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))
	// setup router
	router := http.NewServeMux()

	router.HandleFunc("GET /", func (w http.ResponseWriter , r *http.Request)  {
		w.Write([]byte("welcome to students api"))
	})

	router.HandleFunc("POST /api/students", student.New(storage))
	router.HandleFunc("GET /api/students/{id}", student.GetById(storage))
	router.HandleFunc("GET /api/students", student.GetList(storage))
	router.HandleFunc("PATCH /api/students/{id}", student.UpdateStudentById(storage))
	router.HandleFunc("DELETE /api/students/{id}", student.DeleteStudent(storage))

	server := http.Server{
		Addr: cfg.Addr,
		Handler: router,
	}
	// fmt.Printf("Server started %s", cfg.HTTPServer.Addr)

    slog.Info("Server started", slog.String("address", cfg.Addr))

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	go func (){
	err := server.ListenAndServe()
	if err != nil {
		log.Fatal("failed to start the server")
	}

	}()

	<-done

	slog.Info("Shutting down the server")

	ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
    defer cancel()


	if err := server.Shutdown(ctx)
        err != nil {
		slog.Error("Failed to sutdown  server", slog.String("error", err.Error()))
	 }

	 slog.Info("Server shutdown successfully")

	
	// setup server
}