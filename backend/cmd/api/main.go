package main

import (
	"context"
	"database/sql"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/kemnaker/perjadin-backend/internal/config"
	"github.com/kemnaker/perjadin-backend/internal/domain/auth"
	"github.com/kemnaker/perjadin-backend/internal/domain/chatbot"
	"github.com/kemnaker/perjadin-backend/internal/domain/dalkot"
	"github.com/kemnaker/perjadin-backend/internal/domain/financereport"
	"github.com/kemnaker/perjadin-backend/internal/domain/fundsource"
	"github.com/kemnaker/perjadin-backend/internal/domain/gup"
	"github.com/kemnaker/perjadin-backend/internal/domain/gupls"
	"github.com/kemnaker/perjadin-backend/internal/domain/gupreport"
	"github.com/kemnaker/perjadin-backend/internal/domain/master"
	"github.com/kemnaker/perjadin-backend/internal/domain/notification"
	"github.com/kemnaker/perjadin-backend/internal/domain/pimpinan"
	"github.com/kemnaker/perjadin-backend/internal/domain/record"
	telegrambot "github.com/kemnaker/perjadin-backend/internal/domain/telegram"
	"github.com/kemnaker/perjadin-backend/internal/domain/user"
	"github.com/kemnaker/perjadin-backend/internal/middleware"
	"github.com/kemnaker/perjadin-backend/internal/seeder"
	"github.com/kemnaker/perjadin-backend/pkg/cache"
	"github.com/kemnaker/perjadin-backend/pkg/database"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

func runMigrations(db *sql.DB, sugar *zap.SugaredLogger) {
	sugar.Info("Running migrations...")

	driver, err := postgres.WithInstance(
		db,
		&postgres.Config{},
	)
	if err != nil {
		sugar.Fatalf(
			"Could not create postgres migration driver: %v",
			err,
		)
	}

	migrationSource := "file:///app/db/migrations"
	if _, statErr := os.Stat("/app/db/migrations"); os.IsNotExist(statErr) {
		migrationSource = "file://db/migrations"
	}

	migration, err := migrate.NewWithDatabaseInstance(
		migrationSource,
		"postgres",
		driver,
	)
	if err != nil {
		sugar.Fatalf(
			"Migration initialization failed: %v",
			err,
		)
	}

	if err := migration.Up(); err != nil &&
		err != migrate.ErrNoChange {
		if strings.Contains(
			strings.ToLower(err.Error()),
			"dirty database",
		) {
			sugar.Fatalf(
				"Migration database is dirty. Fix the failed migration and force the correct version manually before restarting. Error: %v",
				err,
			)
		}

		sugar.Fatalf(
			"Migration failed: %v",
			err,
		)
	}

	sugar.Info("Migrations applied successfully.")
}

func main() {
	if _, err := os.Stat("backend/db/migrations"); err == nil {
		_ = os.Chdir("backend")
	}

	cfg := config.LoadConfig()

	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}

	defer func() {
		_ = logger.Sync()
	}()

	sugar := logger.Sugar()

	db, err := database.NewPostgresDB(
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)
	if err != nil {
		sugar.Fatalf(
			"Failed to connect to database: %v",
			err,
		)
	}

	defer func() {
		sugar.Info("Closing database connection...")

		if closeErr := db.Close(); closeErr != nil {
			sugar.Errorf(
				"Error closing database connection: %v",
				closeErr,
			)
		}
	}()

	rdb, err := cache.NewRedisClient(cfg)
	if err != nil {
		sugar.Warnf(
			"Failed to connect to Redis: %v. Running without cache.",
			err,
		)

		rdb = nil
	} else {
		defer func() {
			if closeErr := rdb.Close(); closeErr != nil {
				sugar.Errorf(
					"Error closing Redis connection: %v",
					closeErr,
				)
			}
		}()
	}

	runMigrations(db, sugar)

	var superAdminCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM users WHERE email = 'superadmin'").Scan(&superAdminCount)
	if os.Getenv("SEED_DB") == "true" || superAdminCount == 0 {
		sugar.Info("Seeding database...")
		seeder.Seed(db, rdb)
	}

	userRepo := user.NewRepository(db)
	userSvc := user.NewService(
		userRepo,
		cfg,
		rdb,
	)
	userHandler := user.NewHandler(userSvc)

	masterRepo := master.NewRepository(db)
	masterSvc := master.NewService(
		masterRepo,
		rdb,
	)
	masterHandler := master.NewHandler(masterSvc)

	gupRepo := gup.NewRepository(db)
	gupSvc := gup.NewService(gupRepo)
	gupHandler := gup.NewHandler(gupSvc)

	gupReportRepo := gupreport.NewRepository(db)
	gupReportSvc := gupreport.NewService(gupReportRepo)
	gupReportHandler := gupreport.NewHandler(gupReportSvc)

	gupLsRepo := gupls.NewRepository(db)
	gupLsSvc := gupls.NewService(gupLsRepo)
	gupLsHandler := gupls.NewHandler(gupLsSvc)

	fundSourceRepo := fundsource.NewRepository(db)
	fundSourceSvc := fundsource.NewService(fundSourceRepo)
	fundSourceHandler := fundsource.NewHandler(fundSourceSvc)

	financeReportRepo := financereport.NewRepository(db)
	financeReportRepo.SetRedisClient(rdb)
	financeReportHandler := financereport.NewHandler(financeReportRepo)

	dalkotRepo := dalkot.NewRepository(db)
	dalkotSvc := dalkot.NewService(dalkotRepo)
	dalkotHandler := dalkot.NewHandler(dalkotSvc)

	pimpinanRepo := pimpinan.NewRepository(db)
	pimpinanSvc := pimpinan.NewService(pimpinanRepo)
	pimpinanHandler := pimpinan.NewHandler(pimpinanSvc)

	chatbotRepo := chatbot.NewRepository(db)
	chatbotSvc := chatbot.NewService(chatbotRepo)
	chatbotHandler := chatbot.NewHandler(chatbotSvc)

	recordRepo := record.NewRepository(db)
	recordSvc := record.NewService(
		recordRepo,
		cfg,
		rdb,
	)
	recordHandler := record.NewHandler(
		recordSvc,
		userRepo,
		cfg,
		masterSvc,
	)

	telegramHandler := telegrambot.NewHandler(db, cfg.Telegram.BotToken, cfg.Telegram.WebhookSecret, cfg.Telegram.AppURL, recordSvc)
	notifSvc := notification.NewService(db, cfg)
	notifHandler := notification.NewHandler(notifSvc)
	recordHandler.SetNotifier(notifSvc)
	dalkotHandler.SetNotifier(notifSvc)

	authSvc := auth.NewService(
		userRepo,
		cfg,
		rdb,
	)
	authHandler := auth.NewHandler(authSvc)

	if err := os.MkdirAll(
		"uploads",
		0o755,
	); err != nil {
		sugar.Warnf(
			"Failed to create uploads directory: %v",
			err,
		)
	}

	if err := os.MkdirAll(
		"uploads/dalkot",
		0o755,
	); err != nil {
		sugar.Warnf(
			"Failed to create Dalkot uploads directory: %v",
			err,
		)
	}

	e := echo.New()

	e.HideBanner = true
	e.Use(echoMiddleware.Logger())
	e.Use(echoMiddleware.Recover())
	e.Use(echoMiddleware.CORS())
	e.Use(echoMiddleware.BodyLimit("50M"))

	e.Static(
		"/uploads",
		"uploads",
	)

	api := e.Group("/api/v1")

	api.POST(
		"/auth/login",
		authHandler.Login,
	)
	api.POST(
		"/auth/register",
		authHandler.Register,
	)
	api.GET(
		"/auth/demo-users",
		authHandler.GetDemoUsers,
	)

	// Telegram webhook is authenticated by Telegram secret header, not the user JWT.
	api.POST("/telegram/webhook", telegramHandler.Webhook)

	protected := api.Group("")

	protected.Use(
		middleware.JWTMiddleware(
			cfg,
			userRepo,
		),
	)

	protected.GET(
		"/auth/me",
		authHandler.GetMe,
	)
	protected.PUT(
		"/auth/me",
		userHandler.UpdateMyProfile,
	)
	protected.PUT(
		"/auth/change-password",
		authHandler.ChangePassword,
	)

	protected.POST("/telegram/link-code", telegramHandler.CreateLinkCode)
	protected.GET("/notifications", notifHandler.List)
	protected.PUT("/notifications/read-all", notifHandler.MarkAllRead)
	protected.PUT("/notifications/:id/read", notifHandler.MarkRead)
	protected.GET("/notifications/push/vapid-public-key", notifHandler.GetVAPIDPublicKey)
	protected.POST("/notifications/push/subscribe", notifHandler.SubscribePush)
	protected.POST("/notifications/push/unsubscribe", notifHandler.UnsubscribePush)
	protected.POST("/notifications/push/test", notifHandler.SendTestPush)
	protected.POST(
		"/notifications/remind-report",
		notifHandler.RemindReport,
		middleware.RoleMiddleware("super_admin", "tim_keuangan", "kasubag", "admin"),
	)

	telegramAdmin := protected.Group("/telegram/admin")
	telegramAdmin.Use(middleware.RoleMiddleware("super_admin", "tim_keuangan", "admin", "kasubag"))
	telegramAdmin.GET("/accounts", telegramHandler.AdminAccounts)
	telegramAdmin.GET("/pending-reports", telegramHandler.AdminPendingReports)
	telegramAdmin.POST("/activation-codes", telegramHandler.CreateAdminActivationCode)
	telegramAdmin.POST("/reminders", telegramHandler.SendAdminReminder)

	protected.POST(
		"/upload",
		recordHandler.UploadFile,
	)

	protected.GET(
		"/dashboard/summary",
		recordHandler.GetDashboardSummary,
	)

	// Conversational chatbot entry point. The command is interpreted first;
	// analytics are loaded only after a recognized user message.
	protected.POST(
		"/chatbot/message",
		chatbotHandler.SendMessage,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
			"protokol",
			"staf",
			"pimpinan",
		),
	)

	// Chatbot analytics. GUP is restricted to financial roles.
	protected.GET(
		"/chatbot/gup",
		chatbotHandler.GetGUP,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
		),
	)
	// Luar Kota and Dalam Kota are also available to Protokol/Staf/Pimpinan,
	// but the service automatically scopes non-admin users to their own data.
	protected.GET(
		"/chatbot/luar-kota",
		chatbotHandler.GetOutsideCity,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
			"protokol",
			"staf",
			"pimpinan",
		),
	)
	protected.GET(
		"/chatbot/dalam-kota",
		chatbotHandler.GetInsideCity,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
			"protokol",
			"staf",
			"pimpinan",
		),
	)

	protected.GET(
		"/records",
		recordHandler.GetRecords,
	)
	protected.GET(
		"/agenda-pimpinan",
		recordHandler.GetAgendaPimpinan,
	)
	protected.GET(
		"/records/paginated",
		recordHandler.GetPaginatedRecords,
	)
	protected.POST(
		"/records",
		recordHandler.CreateRecord,
	)
	protected.GET(
		"/records/:id",
		recordHandler.GetRecordByID,
	)
	protected.GET(
		"/records/:id/spd-stream",
		recordHandler.ExportSpdPDF,
	)
	protected.GET(
		"/records/:id/spd-docx",
		recordHandler.ExportSpdDocx,
	)
	protected.GET(
		"/records/:id/laporan-stream",
		recordHandler.ExportLaporanPDF,
	)
	protected.GET(
		"/records/:id/laporan-docx",
		recordHandler.ExportLaporanDocx,
	)
	protected.GET(
		"/records/:id/rincian-stream",
		recordHandler.ExportRincianPDF,
	)
	protected.GET(
		"/records/:id/rincian-docx",
		recordHandler.ExportRincianDocx,
	)
	protected.GET(
		"/records/:id/surat-tugas-stream",
		recordHandler.ExportSuratTugasPDF,
	)
	protected.GET(
		"/records/:id/surat-tugas-docx",
		recordHandler.ExportSuratTugasDocx,
	)
	protected.POST(
		"/surat-tugas/preview-stream",
		recordHandler.PreviewSuratTugasPDF,
	)
	protected.POST(
		"/surat-tugas/preview-docx",
		recordHandler.PreviewSuratTugasDocx,
	)
	protected.PUT(
		"/records/:id",
		recordHandler.UpdateRecord,
	)
	protected.DELETE(
		"/records/:id",
		recordHandler.DeleteRecord,
	)
	protected.DELETE(
		"/records/spd/:spd",
		recordHandler.DeleteRecordsBySpd,
	)
	protected.POST(
		"/records/import",
		recordHandler.ImportExcel,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
		),
	)

	protected.GET(
		"/users",
		userHandler.GetUsers,
	)
	protected.GET(
		"/users/next-telegram-id",
		userHandler.GetNextTelegramID,
		middleware.RoleMiddleware(
			"super_admin",
		),
	)
	protected.POST(
		"/users",
		userHandler.CreateUser,
		middleware.RoleMiddleware(
			"super_admin",
		),
	)
	protected.PUT(
		"/users/:id",
		userHandler.UpdateUser,
		middleware.RoleMiddleware(
			"super_admin",
		),
	)
	protected.DELETE(
		"/users/:id",
		userHandler.DeleteUser,
		middleware.RoleMiddleware(
			"super_admin",
		),
	)

	protected.GET(
		"/master/provinces",
		masterHandler.GetProvinces,
	)
	protected.GET(
		"/master/sbm-rates",
		masterHandler.GetSBMRates,
	)
	protected.GET(
		"/master/settings",
		masterHandler.GetSettings,
	)
	protected.PUT(
		"/master/settings",
		masterHandler.UpdateSettings,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
		),
	)

	// Pimpinan & Pendamping CRUD routes (Read-only for staff/protokol/pimpinan; write restricted to admin/finance/kasubag)
	protected.GET("/pimpinan", pimpinanHandler.GetAll)
	protected.GET("/pimpinan/:id", pimpinanHandler.GetByID)
	protected.POST(
		"/pimpinan",
		pimpinanHandler.Create,
		middleware.RoleMiddleware("super_admin", "tim_keuangan", "kasubag"),
	)
	protected.PUT(
		"/pimpinan/:id",
		pimpinanHandler.Update,
		middleware.RoleMiddleware("super_admin", "tim_keuangan", "kasubag"),
	)
	protected.DELETE(
		"/pimpinan/:id",
		pimpinanHandler.Delete,
		middleware.RoleMiddleware("super_admin", "tim_keuangan", "kasubag"),
	)
	protected.POST(
		"/pimpinan/:id/pendamping",
		pimpinanHandler.AddPendamping,
		middleware.RoleMiddleware("super_admin", "tim_keuangan", "kasubag"),
	)
	protected.DELETE(
		"/pimpinan/:id/pendamping/:pendampingId",
		pimpinanHandler.DeletePendamping,
		middleware.RoleMiddleware("super_admin", "tim_keuangan", "kasubag"),
	)

	gupGroup := protected.Group(
		"/gup",
	)

	gupGroup.Use(
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
		),
	)

	gupGroup.GET(
		"",
		gupHandler.List,
	)
	gupGroup.GET(
		"/master",
		gupHandler.GetMaster,
	)
	gupGroup.POST(
		"/procurement-types",
		gupHandler.CreateProcurementType,
		middleware.RoleMiddleware("super_admin", "tim_keuangan"),
	)
	gupGroup.PUT(
		"/procurement-types/:id",
		gupHandler.UpdateProcurementType,
		middleware.RoleMiddleware("super_admin", "tim_keuangan"),
	)
	gupGroup.DELETE(
		"/procurement-types/:id",
		gupHandler.DeleteProcurementType,
		middleware.RoleMiddleware("super_admin", "tim_keuangan"),
	)
	gupGroup.GET(
		"/:id",
		gupHandler.GetByID,
	)
	gupGroup.POST(
		"",
		gupHandler.Create,
	)
	gupGroup.PUT(
		"/:id",
		gupHandler.Update,
	)
	gupGroup.DELETE(
		"/:id",
		gupHandler.Delete,
	)

	protected.GET(
		"/gup-report",
		gupReportHandler.GetReport,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
		),
	)
	protected.PUT(
		"/gup-report/budget",
		gupReportHandler.SaveBudget,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
		),
	)

	protected.GET(
		"/gup-ls",
		gupLsHandler.Get,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
		),
	)
	protected.PUT(
		"/gup-ls",
		gupLsHandler.Save,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
		),
	)

	financeReportGroup := protected.Group("/finance-report")
	financeReportGroup.Use(
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
			"protokol",
			"staf",
			"pimpinan",
		),
	)
	financeReportGroup.GET("", financeReportHandler.GetReport)
	financeReportGroup.GET("/export", financeReportHandler.ExportExcel)
	financeReportGroup.PUT("/:recordId/meta", financeReportHandler.UpdateMeta)

	protected.GET(
		"/finance-sources/options",
		fundSourceHandler.GetSourceOptions,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
			"protokol",
			"staf",
			"pimpinan",
		),
	)

	fundSourceGroup := protected.Group("/finance-sources")
	fundSourceGroup.Use(
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
		),
	)
	fundSourceGroup.GET("", fundSourceHandler.GetDashboard)
	fundSourceGroup.POST("", fundSourceHandler.CreateSource)
	fundSourceGroup.PUT("/:id", fundSourceHandler.UpdateSource)
	fundSourceGroup.DELETE("/:id", fundSourceHandler.DeleteSource)
	fundSourceGroup.POST("/allocations", fundSourceHandler.CreateAllocation)
	fundSourceGroup.DELETE("/allocations/:id", fundSourceHandler.DeleteAllocation)

	dalkotGroup := protected.Group(
		"/dalkot",
	)

	dalkotGroup.Use(
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
			"protokol",
			"staf",
			"pimpinan",
		),
	)

	dalkotGroup.GET(
		"",
		dalkotHandler.List,
	)
	dalkotGroup.GET(
		"/master",
		dalkotHandler.GetMaster,
	)
	dalkotGroup.GET(
		"/recap",
		dalkotHandler.GetRecap,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
		),
	)

	dalkotGroup.GET(
		"/recap/monthly-spj",
		dalkotHandler.GetMonthlySPJRecap,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
		),
	)
	dalkotGroup.GET(
		"/:id",
		dalkotHandler.GetByID,
	)
	dalkotGroup.POST(
		"",
		dalkotHandler.Create,
	)
	dalkotGroup.PUT(
		"/:id",
		dalkotHandler.Update,
	)
	dalkotGroup.PUT(
		"/:id/verify",
		dalkotHandler.Verify,
		middleware.RoleMiddleware(
			"super_admin",
			"tim_keuangan",
			"kasubag",
		),
	)
	dalkotGroup.DELETE(
		"/:id",
		dalkotHandler.Delete,
	)

	telegramHandler.StartReminderWorker(context.Background())
	if cfg.Telegram.PublicBaseURL != "" && cfg.Telegram.BotToken != "" && cfg.Telegram.WebhookSecret != "" {
		go func() {
			// Give the HTTP server a moment to start before registering the webhook.
			time.Sleep(3 * time.Second)
			if err := telegramHandler.RegisterWebhook(cfg.Telegram.PublicBaseURL); err != nil {
				sugar.Errorf("Telegram webhook registration failed: %v", err)
				return
			}
			sugar.Info("Telegram webhook registered successfully")
		}()
	}

	go func() {
		sugar.Infof(
			"API server starting on port %s",
			cfg.App.Port,
		)

		if err := e.Start(
			":" + cfg.App.Port,
		); err != nil &&
			err != http.ErrServerClosed {
			sugar.Fatalf(
				"API server failed: %v",
				err,
			)
		}
	}()

	go func() {
		sugar.Info(
			"Starting pprof on port 6060 for internal memory telemetry",
		)

		if err := http.ListenAndServe(
			"0.0.0.0:6060",
			nil,
		); err != nil &&
			err != http.ErrServerClosed {
			sugar.Warnf(
				"pprof server failed: %v",
				err,
			)
		}
	}()

	quit := make(
		chan os.Signal,
		1,
	)

	signal.Notify(
		quit,
		os.Interrupt,
		syscall.SIGTERM,
	)

	receivedSignal := <-quit

	sugar.Infof(
		"Shutdown signal received: %s",
		receivedSignal.String(),
	)

	shutdownContext, cancel :=
		context.WithTimeout(
			context.Background(),
			10*time.Second,
		)

	defer cancel()

	if err := e.Shutdown(
		shutdownContext,
	); err != nil {
		sugar.Errorf(
			"Graceful shutdown failed: %v",
			err,
		)

		if closeErr := e.Close(); closeErr != nil {
			sugar.Errorf(
				"Forced server close failed: %v",
				closeErr,
			)
		}
	}

	sugar.Info("Server exited properly.")
}
