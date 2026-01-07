package cmd

import (
	"hls_converter/internal/config"
	handlers "hls_converter/internal/delivery/api"
	infrastructure "hls_converter/internal/infrastructure/usecase"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func StartAPI() {
	confg := config.LoadConfig()

	app := fiber.New(fiber.Config{
		BodyLimit: 500 * 1024 * 1024, // 500 MB default, change as needed (e.g., 10MB)
		// BodyLimit: 10 * 1024 * 1024, // 10MB
	})

	// configure cors
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
		AllowMethods: "GET, POST, PUT, DELETE",
	}))

	// add static files
	app.Static("/encrypted-hls", confg.EncryptedHlsPath)
	app.Static("/hls", confg.HLSPath)
	app.Static("/video", confg.VideoPath)

	// define usecase
	videoUsecase := infrastructure.NewVideoUsecase(confg)

	// define handlers
	videoHandler := handlers.NewVideoHandler(videoUsecase)

	// define routes
	app.Post("/convert-to-hls", videoHandler.ConvertToHLS)
	app.Post("/convert-to-hls-encrypted", videoHandler.ConvertToHLSEncrypted)
	app.Post("/encrypt-video-by-id/:video_id", videoHandler.EncyptVideoById)

	log.Println("Starting server on port", confg.Port)
	app.Listen(":" + confg.Port)

}
