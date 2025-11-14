package server

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"Reviewer_assignment_service/internal/db"
	team_handler "Reviewer_assignment_service/internal/handlers/team"
	user_handler "Reviewer_assignment_service/internal/handlers/user"
	team_repository "Reviewer_assignment_service/internal/repository/team"
	user_repository "Reviewer_assignment_service/internal/repository/user"
	team_service "Reviewer_assignment_service/internal/service/team"
	user_service "Reviewer_assignment_service/internal/service/user"

	"github.com/go-chi/chi/v5"
)

func Start(port string) {
	ctx := context.Background()

	pool, err := db.InitPool(ctx)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer pool.Close()

	teamRepo := team_repository.NewTeamRepo(pool)
	teamSrv := team_service.NewTeamService(teamRepo)
	teamH := team_handler.NewTeamHandler(teamSrv)

	userRepo := user_repository.NewUserRepo(pool)
	userSrv := user_service.NewUserService(userRepo)
	userH := user_handler.NewUserHandler(userSrv)

	r := chi.NewRouter()

	r.Route("/team", func(r chi.Router) {
		r.Post("/add", teamH.AddTeam)
		r.Get("/get", teamH.GetTeam)
	})

	r.Route("/users", func(r chi.Router) {
		r.Post("/setIsActive", userH.SetIsActive)
	})

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("Starting server on port %s\n", port)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down reviewer-assignment-service")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown failed: %v", err)
	} else {
		log.Println("server shutdown successfully")
	}
}
