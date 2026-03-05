package main

import (
	"log"

	"github.com/dewdroid/interview-assignment/app/activitylog"
	"github.com/dewdroid/interview-assignment/app/auth"
	"github.com/dewdroid/interview-assignment/app/middleware"
	"github.com/dewdroid/interview-assignment/app/server"
	"github.com/dewdroid/interview-assignment/app/utils"
	"github.com/dewdroid/interview-assignment/config"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

func main() {
	appConfig := config.LoadConfig()

	app := fiber.New(fiber.Config{
		StructValidator: utils.NewStructValidator(),
	})
	app.Use(recoverer.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     appConfig.CorsAllowOrigin,
		AllowCredentials: true,
	}))
	app.Use(helmet.New())
	app.Use(requestid.New())
	app.Use(logger.New(logger.Config{
		Format: logger.JSONFormat,
	}))

	// setup services
	activityLogService := activitylog.NewService()

	// auth
	authService := auth.NewService(appConfig.JWTSecret, appConfig.JWTExpiration, activityLogService)
	authHandler := auth.NewHandler(authService)
	app.Post("/auth/login", authHandler.Login)

	// JWT-protected routes
	protectedAPIGroup := app.Group("", middleware.NewJWTAuth(appConfig.JWTSecret))

	// log (for testing)
	activityLogHandler := activitylog.NewHandler(activityLogService)
	protectedAPIGroup.Get("/logs", activityLogHandler.ListLogs)

	// server
	serverService := server.NewService(appConfig.InfraAPIBaseURL,
		appConfig.InfraAPITimeout,
		appConfig.InfraAPIMaxRetries,
		appConfig.InfraAPIRetryDelay,
		activityLogService,
	)
	serverHandler := server.NewHandler(serverService)
	protectedAPIGroup.Get("/servers", serverHandler.ListServers)
	protectedAPIGroup.Post("/servers", serverHandler.CreateServer)
	protectedAPIGroup.Post("/servers/:server_id/power", serverHandler.ChangePowerStatus)

	if err := app.Listen(":" + appConfig.Port); err != nil {
		log.Fatal(err)
	}
}
