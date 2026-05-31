package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"organizational-structure/internal/core/config"
	"organizational-structure/internal/core/middleware"

	deptRepo "organizational-structure/internal/features/department/repository"
	deptService "organizational-structure/internal/features/department/service"
	deptHTTP "organizational-structure/internal/features/department/transport/http"

	empRepo "organizational-structure/internal/features/employee/repository"
	empService "organizational-structure/internal/features/employee/service"
	empHTTP "organizational-structure/internal/features/employee/transport/http"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type App struct {
	cfg    *config.Config
	logger *zap.Logger
	db     *gorm.DB
	server *http.Server
}

func New(cfg *config.Config, logger *zap.Logger, db *gorm.DB) *App {
	mux := http.NewServeMux()

	departmentRepository := deptRepo.NewDepartmentRepository(db)
	employeeRepository := empRepo.NewEmployeeRepository(db)

	departmentService := deptService.NewDepartmentService(departmentRepository)
	employeeService := empService.NewEmployeeService(employeeRepository, departmentRepository)

	departmentHandler := deptHTTP.NewHandler(departmentService, logger)
	employeeHandler := empHTTP.NewHandler(employeeService, logger)

	deptHTTP.RegisterRoutes(mux, departmentHandler)
	empHTTP.RegisterRoutes(mux, employeeHandler)

	handler := middleware.Logging(logger)(mux)

	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &App{
		cfg:    cfg,
		logger: logger,
		db:     db,
		server: server,
	}
}

func (a *App) Run() error {
	a.logger.Info("starting http server", zap.String("addr", a.server.Addr))
	if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server error: %w", err)
	}
	return nil
}

func (a *App) Shutdown(ctx context.Context) error {
	a.logger.Info("shutting down http server")
	return a.server.Shutdown(ctx)
}
