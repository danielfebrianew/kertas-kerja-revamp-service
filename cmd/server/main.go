// @title           Kertas Kerja Revamp API
// @version         1.0
// @description     REST API for Kertas Kerja Revamp (Pohon Kinerja management)
// @BasePath        /
package main

import (
	"net/http"
	"os"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	echoSwagger "github.com/swaggo/echo-swagger"

	"kertas-kerja/config"
	_ "kertas-kerja/docs"
	"kertas-kerja/internal/exception"
	"kertas-kerja/internal/handler"
	"kertas-kerja/internal/repository"
	"kertas-kerja/internal/service"
	"kertas-kerja/pkg/database"
)

// customValidator wraps go-playground/validator for Echo.
type customValidator struct {
	v *validator.Validate
}

func (cv *customValidator) Validate(i interface{}) error {
	return cv.v.Struct(i)
}

func main() {
	// --- Logger ---
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	// --- Config ---
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	// --- Database ---
	db, err := database.Connect(cfg.Database.DSN)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer db.Close()

	if err := database.RunMigrations(db.DB, "migrations"); err != nil {
		log.Fatal().Err(err).Msg("failed to run migrations")
	}

	// --- Wire dependencies ---
	pohonRepo := repository.NewPohonKinerjaRepository(db)
	indikatorRepo := repository.NewIndikatorRepository(db)
	targetRepo := repository.NewTargetRepository(db)

	pohonSvc := service.NewPohonKinerjaService(pohonRepo, indikatorRepo, targetRepo)
	indikatorSvc := service.NewIndikatorService(indikatorRepo, targetRepo, pohonRepo)
	targetSvc := service.NewTargetService(targetRepo, indikatorRepo)

	pohonHandler := handler.NewPohonKinerjaHandler(pohonSvc)
	indikatorHandler := handler.NewIndikatorHandler(indikatorSvc)
	targetHandler := handler.NewTargetHandler(targetSvc)

	// --- Echo ---
	e := echo.New()
	e.HideBanner = true
	e.Validator = &customValidator{v: validator.New()}

	// Middlewares
	e.Use(middleware.Recover())
	e.Use(zerologMiddleware())

	// Custom error handler
	e.HTTPErrorHandler = exception.GlobalExceptionHandler

	// --- Routes ---
	// Swagger
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Pohon Kinerja
	pk := e.Group("/pohon-kinerja")
	pk.GET("/tematik/:tahun", pohonHandler.GetTematik)
	pk.GET("/count", pohonHandler.CountPohon)
	pk.GET("/opd/:kodeOpd/:tahun/strategic", pohonHandler.GetStrategicList)
	pk.GET("/opd/:kodeOpd/:tahun", pohonHandler.GetOpdTree)
	pk.GET("/:id", pohonHandler.GetTreeById)
	pk.POST("", pohonHandler.Create)
	pk.PUT("/:id", pohonHandler.Update)
	pk.DELETE("/:id", pohonHandler.Delete)

	// Indikator
	e.DELETE("/indikator/:id", indikatorHandler.Delete)

	// Target
	e.DELETE("/target/:id", targetHandler.Delete)

	// --- Start ---
	log.Info().Str("port", cfg.Server.Port).Msg("starting server")
	if err := e.Start(cfg.Server.Port); err != nil && err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("server error")
	}
}

func zerologMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			log.Info().
				Str("method", c.Request().Method).
				Str("path", c.Request().URL.Path).
				Int("status", c.Response().Status).
				Dur("latency", time.Since(start)).
				Msg("request")
			return err
		}
	}
}
