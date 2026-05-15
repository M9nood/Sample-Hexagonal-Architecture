package serve

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"demo-notice-service/adapters/primary/api"
	"demo-notice-service/config"
	"demo-notice-service/internal"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start HTTP server",
		RunE: func(cmd *cobra.Command, args []string) error {
			e := echo.New()
			ctx := context.Background()
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			fmt.Printf("Starting server with config: %+v\n", cfg.NoticeBucket)
			fmt.Printf("Starting server with port: %+v\n", cfg.Port)

			deps, err := internal.NewHTTPHandler(ctx, cfg)
			if err != nil {
				return err
			}

			e.HTTPErrorHandler = api.ErrorHandler
			deps.NoticeHandler.RegisterRoutes(e)

			ctx, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer cancel()

			sc := echo.StartConfig{
				Address:         fmt.Sprintf(":%s", cfg.Port),
				GracefulTimeout: 10 * time.Second,
			}

			// Middleware
			e.Use(middleware.Recover())
			e.Use(middleware.RequestID())

			if err := sc.Start(ctx, e); err != nil {
				slog.Error("server error", "error", err)
				return err
			}

			return nil
		},
	}
}
