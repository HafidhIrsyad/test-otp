package main

import (
	"fmt"
	"net/http"

	"otp-service/config"
	"otp-service/handlers"
	"otp-service/models"
	"otp-service/repository"
	"otp-service/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/rs/zerolog"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log := zerolog.New(nil)

	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User,
		cfg.Database.Password, cfg.Database.DBName, cfg.Database.SSLMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}

	if err := db.AutoMigrate(&models.OTP{}); err != nil {
		log.Fatal().Err(err).Msg("failed to migrate database")
	}

	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type"},
	}))

	otpRepo := repository.NewOTPRepository(db, &cfg.OTP)
	otpService := service.NewOTPHandler(otpRepo)

	otpHandler := handlers.NewOTPHandler(otpService)
	r.Post("/otp/request", otpHandler.RequestOTP)
	r.Post("/otp/validate", otpHandler.ValidateOTP)

	addr := fmt.Sprintf("%s:%d", cfg.App.Host, cfg.App.Port)
	log.Info().Str("addr", addr).Msg("starting server")
	http.ListenAndServe(addr, r)
}
