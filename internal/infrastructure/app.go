package infrastructure

import (
	"context"
	"fmt"
	"net/http"
	"time"

	adapterhttp "test-backend-1-kevlon-pixel/internal/adapters/input/http"
	adapterconference "test-backend-1-kevlon-pixel/internal/adapters/output/conference"
	adapterdb "test-backend-1-kevlon-pixel/internal/adapters/output/database"
	"test-backend-1-kevlon-pixel/internal/config"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	coreservices "test-backend-1-kevlon-pixel/internal/core/services"
	"test-backend-1-kevlon-pixel/internal/infrastructure/database/postgres"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type App struct {
	cfg                   *config.Config
	logger                *zap.Logger
	httpServer            *http.Server
	dbPool                *pgxpool.Pool
	slotMaintenanceRunner *SlotMaintenanceRunner
}

func NewApp(cfg *config.Config, logger *zap.Logger) (*App, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}

	gin.SetMode(cfg.Server.Mode)

	dbPool, err := postgres.NewConnection(&cfg.Database, logger)
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	repositories := adapterdb.NewRepositoryRegistry(dbPool, logger)
	authService := coreservices.NewAuthService(repositories.Users(), cfg.Auth.JWTSecret, domaintypes.SystemClock{}, logger)
	roomService := coreservices.NewRoomService(repositories.Rooms(), domaintypes.SystemClock{}, logger)
	uow := postgres.NewUnitOfWork(dbPool, logger)
	slotMaterializationService := coreservices.NewSlotMaterializationService(
		repositories.Rooms(),
		repositories.Schedules(),
		repositories.Slots(),
		uow,
		domaintypes.SystemClock{},
		cfg.Slots.HorizonDays,
		logger,
	)
	scheduleService := coreservices.NewScheduleService(
		uow,
		slotMaterializationService,
		domaintypes.SystemClock{},
		logger,
	)
	slotService := coreservices.NewSlotService(repositories.Slots(), domaintypes.SystemClock{}, logger)
	slotMaintenanceService := coreservices.NewSlotMaintenanceService(
		repositories.Schedules(),
		repositories.Slots(),
		domaintypes.SystemClock{},
		cfg.Slots.HorizonDays,
		logger,
	)
	conferenceClient := adapterconference.NewMockClient(cfg.Conference.MockMode, logger)
	bookingService := coreservices.NewBookingService(repositories.Bookings(), repositories.Slots(), conferenceClient, domaintypes.SystemClock{}, logger)

	healthHandler := adapterhttp.NewHealthHandler()
	authHandler := adapterhttp.NewAuthHandler(authService, logger)
	roomHandler := adapterhttp.NewRoomHandler(roomService, authService, logger)
	scheduleHandler := adapterhttp.NewScheduleHandler(scheduleService, authService, logger)
	slotHandler := adapterhttp.NewSlotHandler(slotService, authService, logger)
	bookingHandler := adapterhttp.NewBookingHandler(bookingService, authService, logger)
	router := NewRouter(logger, healthHandler, authHandler, roomHandler, scheduleHandler, slotHandler, bookingHandler)

	server := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	slotMaintenanceRunner := NewSlotMaintenanceRunner(slotMaintenanceService, cfg.Slots.MaintenanceInterval, logger)
	slotMaintenanceRunner.Start()

	return &App{
		cfg:                   cfg,
		logger:                logger,
		httpServer:            server,
		dbPool:                dbPool,
		slotMaintenanceRunner: slotMaintenanceRunner,
	}, nil
}

func (a *App) HTTPServer() *http.Server {
	return a.httpServer
}

func (a *App) Close() {
	if a.slotMaintenanceRunner != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := a.slotMaintenanceRunner.Stop(ctx); err != nil && a.logger != nil {
			a.logger.Error("failed to stop slot maintenance runner", zap.Error(err))
		}
	}

	if a.dbPool != nil {
		a.dbPool.Close()
	}
}
