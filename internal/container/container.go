package container

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"

	"assess/internal/auth"
	"assess/internal/database"
	"assess/internal/gateways/google"
	"assess/internal/repositories"
	"assess/internal/services"
	"assess/internal/store"
)

type Container struct {
	// Application infrastructure
	DB    *database.Database
	Store *store.Store

	// Authentication
	OAuthService *auth.OAuthService
	HTTPClient   *http.Client

	// External gateways
	GatewayFactory *google.GatewayFactory

	// Repositories
	Students  *repositories.StudentRepository
	Results   *repositories.ResultRepository
	SyncQueue *repositories.SyncQueueRepository
	SBA       *repositories.SBAResultRepository
	Dashboard *repositories.DashboardRepository
	// Repositories
	Reports *repositories.ReportRepository

	// Services
	StudentService    *services.StudentService
	ResultService     *services.ResultService
	OnboardingService *services.OnboardingService
	SyncService       *services.SyncService
	AuthService       *services.AuthService
	SBAService        *services.SBAService
	DashboardService  *services.DashboardService
	ReportService     *services.ReportService
	// OnboardingService *services.OnboardingService

	// Application API
	// AssessAPI *api.AssessAPI
}

func New(ctx context.Context, dataDir string) (*Container, error) {

	c := &Container{}

	// ----------------------------------------
	// Store
	// ----------------------------------------

	appStore, err := store.New(dataDir)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize store: %w",
			err,
		)
	}

	c.Store = appStore

	// ----------------------------------------
	// Database
	// ----------------------------------------

	db, err := database.New(filepath.Join(dataDir, "database"))

	if err != nil {
		return nil, fmt.Errorf(
			"initialize database: %w",
			err,
		)
	}

	c.DB = db

	// ----------------------------------------
	// Migrations
	// ----------------------------------------

	if err := database.RunMigrations(db.DB); err != nil {

		db.Close()

		return nil, fmt.Errorf(
			"run database migrations: %w",
			err,
		)
	}

	// ----------------------------------------
	// Repositories
	// ----------------------------------------

	c.SyncQueue = repositories.NewSyncQueueRepository(db.DB)

	c.Students = repositories.NewStudentRepository(
		db.DB,
		c.SyncQueue,
		c.Store,
	)

	c.Results = repositories.NewResultRepository(
		db.DB,
		c.SyncQueue,
	)

	c.SBA = repositories.NewSBAResultRepository(db.DB)

	c.Dashboard = repositories.NewDashboardRepository(db.DB)

	c.Reports = repositories.NewReportRepository(db.DB)

	// ----------------------------------------
	// OAuth
	// ----------------------------------------

	oauthService, err := auth.NewOAuthService(ctx, c.Store)

	if err != nil {
		c.Close()

		return nil, fmt.Errorf(
			"initialize OAuth service: %w",
			err,
		)
	}

	c.OAuthService = oauthService

	// ----------------------------------------
	// Authenticated HTTP Client
	// ----------------------------------------

	client, err := oauthService.Client()

	if err != nil {
		c.Close()

		return nil, fmt.Errorf(
			"create authenticated HTTP client: %w",
			err,
		)
	}

	c.HTTPClient = client

	authService, err := services.NewAuthService(c.Store)
	if err != nil {
		c.Close()
		return nil, fmt.Errorf(
			"initialize authentication service: %w",
			err,
		)
	}

	c.AuthService = authService

	// ----------------------------------------
	// Gateway Factory
	// ----------------------------------------

	studentGateway, _ := google.NewStudentGateway(ctx, client, c.Store)

	c.GatewayFactory = google.NewGatewayFactory(ctx, client, c.Store)

	// ----------------------------------------
	// Services
	// ----------------------------------------
	c.StudentService =
		services.NewStudentService(
			c.Students,
			c.GatewayFactory,
		)

	c.ResultService =
		services.NewResultService(
			c.Results,
			c.GatewayFactory,
			c.Store,
		)

	c.SBAService = services.NewSBAService(
		c.GatewayFactory,
		c.Store,
		c.SBA,
	)

	c.DashboardService = services.NewDashboardService(
		c.Dashboard,
		c.Store,
	)

	c.ReportService = services.NewReportService(c.Reports)

	c.OnboardingService = services.NewOnboardingService(c.GatewayFactory, c.Store)

	pullService := services.NewPullService(c.Students, studentGateway)
	pushService := services.NewPushService(c.SyncQueue, c.GatewayFactory)

	c.SyncService = services.NewSyncService(pushService, pullService)

	// ----------------------------------------
	// API
	// ----------------------------------------

	// c.AssessAPI =
	// 	api.NewAssessAPI(
	// 		c.StudentService,
	// 		c.ResultService,
	// 		nil, // DashboardService
	// 		nil, // OnboardingService
	// 	)

	return c, nil
}

func (c *Container) Close() error {
	if c == nil {
		return nil
	}

	if c.DB != nil {
		if err := c.DB.Close(); err != nil {
			return fmt.Errorf(
				"close database: %w",
				err,
			)
		}
	}

	return nil
}
