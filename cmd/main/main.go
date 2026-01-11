package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"vedy/config"
	"vedy/internal/handler"
	"vedy/internal/middleware"
	"vedy/internal/repository/postgres"
	"vedy/internal/service"

	"github.com/go-chi/chi/v5"
)

func main() {
	config, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Config launched")

	db, err := postgres.Connect(*config)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Database connected")

	err = db.Ping(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	r := chi.NewRouter()

	log.Println("Router launched")

	userRepository := postgres.NewUserRepository(db)
	userService := service.NewUserService(userRepository)
	userHandler := handler.NewUserHandler(userService)

	tokenRepository := postgres.NewTokenRepository(db)

	authRepository := postgres.NewAuthRepository(db)
	authService := service.NewAuthService(authRepository, tokenRepository, *config)
	authHandler := handler.NewAuthHandler(authService)

	imageRepository := postgres.NewImageRepository(db)
	imageService := service.NewImageService(imageRepository)
	imageHandler := handler.NewImageHandler(imageService, "C:\\programming\\vedy\\uploads", "/uploads")

	courseRepository := postgres.NewCourseRepository(db)
	courseService := service.NewCourseService(courseRepository)
	courseHandler := handler.NewCourseHandler(courseService)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/register", userHandler.Register())

		r.Route("/auth", func(r chi.Router) {
			r.Post("/email", authHandler.AuthWithEmail())
			r.Post("/phone", authHandler.AuthWithPhone())
			r.Post("/refresh", authHandler.Refresh())
			r.Post("/logout", authHandler.Logout())
		})

		r.With(middleware.AuthMiddleware(authService)).Route("/images", func(r chi.Router) {
			r.Post("/upload", imageHandler.UploadImage())
			r.Get("/{id}", imageHandler.GetImage())
			r.Get("/{slug}", imageHandler.GetImageURL())
		})

		r.With(middleware.AuthMiddleware(authService)).Route("/courses", func(r chi.Router) {
			r.Post("/", courseHandler.Create())
			r.Get("/{courseId}", courseHandler.GetCourseForUser())
		})

		r.With(middleware.AuthMiddleware(authService)).Get("/profile", userHandler.Profile())
	})

	if err = http.ListenAndServe(fmt.Sprintf("%v:%v", config.HTTPConfig.Host, config.HTTPConfig.Port), r); err != nil {
		log.Fatal(err)
	}
}
