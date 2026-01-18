package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"vedy/config"
	"vedy/internal/domain/auth"
	"vedy/internal/domain/course"
	"vedy/internal/domain/image"
	"vedy/internal/domain/user"
	"vedy/internal/infrastructure/postgres"
	"vedy/internal/middleware"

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
	userService := user.NewUserService(userRepository)
	userHandler := user.NewUserHandler(userService)

	tokenRepository := postgres.NewTokenRepository(db)

	authRepository := postgres.NewAuthRepository(db)
	authService := auth.NewAuthService(authRepository, tokenRepository, *config)
	authHandler := auth.NewAuthHandler(*authService)

	imageRepository := postgres.NewImageRepository(db)
	imageService := image.NewImageService(imageRepository)
	imageHandler := image.NewImageHandler(*imageService, "C:\\programming\\vedy\\uploads", "/uploads")

	courseRepository := postgres.NewCourseRepository(db)
	courseService := course.NewCourseService(courseRepository)
	courseHandler := course.NewCourseHandler(*courseService)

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
