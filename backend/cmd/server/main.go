package main

import (
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"

	"cong-alameda-backend/internal/config"
	"cong-alameda-backend/internal/database"
	"cong-alameda-backend/internal/handlers"
	"cong-alameda-backend/internal/middleware"
	"cong-alameda-backend/internal/repositories"
	"cong-alameda-backend/internal/services"
	"cong-alameda-backend/pkg/jwt"
)

func main() {
	// Load .env file if exists (overriding system vars if present)
	if err := godotenv.Overload(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load configuration
	cfg := config.Load()

	jwtSecret, jwtSecretWarning, err := config.ResolveJWTSecret(cfg)
	if err != nil {
		log.Fatalf("Invalid JWT configuration: %v", err)
	}
	if jwtSecretWarning != "" {
		log.Printf("Warning: %s", jwtSecretWarning)
	}

	// Connect to database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("Connected to database successfully")

	// Run database migrations
	if err := database.RunMigrations(db.Pool, "./migrations"); err != nil {
		log.Printf("Warning executing migrations: %v\n", err)
	}

	// Initialize JWT manager
	jwtManager := jwt.NewJWTManager(jwtSecret, cfg.JWTExpiry)

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db.Pool)
	casaRepo := repositories.NewCasaRepository(db.Pool)
	visitaRepo := repositories.NewVisitaRepository(db.Pool)
	notifRepo := repositories.NewNotificacionRepository(db.Pool)

	// Initialize services
	notifService := services.NewNotificacionService(notifRepo)
	casaService := services.NewCasaService(casaRepo, visitaRepo, userRepo, notifService)
	visitaService := services.NewVisitaService(visitaRepo, casaRepo, userRepo, notifService)
	userService := services.NewUserService(userRepo, jwtManager)

	// Initialize email service, rate limiter, and notification service
	emailConfig := services.EmailConfig{
		SMTPHost:     cfg.SMTPHost,
		SMTPPort:     cfg.SMTPPort,
		SMTPUsername: cfg.SMTPUsername,
		SMTPPassword: cfg.SMTPPassword,
		FromEmail:    cfg.FromEmail,
		FromName:     cfg.FromName,
		Enabled:      cfg.SMTPEnabled,
	}

	var emailService services.EmailService
	if cfg.SMTPEnabled {
		emailService = services.NewSMTPEmailService(emailConfig, cfg.FrontendURL)
	} else {
		log.Println("Warning: SMTP_ENABLED is false; password recovery emails are not sent")
		emailService = services.NewConsoleEmailServiceForEnv(cfg.FrontendURL, cfg.Env)
	}
	rateLimiter := services.NewRateLimiter(5 * time.Minute)
	services.InitNotificationService(emailConfig)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(userService, jwtManager, emailService, rateLimiter)
	casaHandler := handlers.NewCasaHandler(casaService, userService)
	visitaHandler := handlers.NewVisitaHandler(visitaService, casaService, userService)
	notifHandler := handlers.NewNotificacionHandler(notifService, userService, casaService)
	userHandler := handlers.NewUserHandler(userService)

	// ====== FASE 2: Grupos, Territorios, Semanas ======
	// Initialize Fase 2 repositories
	grupoRepo := repositories.NewGrupoRepository(db.Pool)
	territorioRepo := repositories.NewTerritorioRepository(db.Pool)
	semanaRepo := repositories.NewSemanaRepository(db.Pool)
	diaRepo := repositories.NewDiaSemanaRepository(db.Pool)

	// Initialize Fase 2 services
	grupoService := services.NewGrupoService(grupoRepo, territorioRepo)
	territorioService := services.NewTerritorioService(territorioRepo, grupoRepo)
	semanaService := services.NewSemanaService(semanaRepo, diaRepo)

	// Initialize Fase 2 handlers
	grupoHandler := handlers.NewGrupoHandler(grupoService)
	territorioHandler := handlers.NewTerritorioHandler(territorioService)
	semanaHandler := handlers.NewSemanaHandler(semanaService)

	// ====== FASE 3: Asignaciones Internas ======
	// Initialize Fase 3 repositories
	tipoAsignRepo := repositories.NewTipoAsignacionRepository(db.Pool)
	asignacionRepo := repositories.NewAsignacionRepository(db.Pool)

	// Initialize Fase 3 services
	asignacionService := services.NewAsignacionService(asignacionRepo, tipoAsignRepo, semanaRepo, diaRepo, userRepo, notifService)

	// Initialize Fase 3 handlers
	asignacionHandler := handlers.NewAsignacionHandler(asignacionService)

	// Initialize ProgramaPredicacion repo, service, handler
	programaPredicacionRepo := repositories.NewProgramaPredicacionRepository(db.Pool)
	programaPredicacionService := services.NewProgramaPredicacionService(programaPredicacionRepo, grupoRepo, territorioRepo)
	programaPredicacionHandler := handlers.NewProgramaPredicacionHandler(programaPredicacionService)

	// Initialize ProgramaVisita repo, service, handler
	programaVisitaRepo := repositories.NewProgramaVisitaRepository(db.Pool)
	programaVisitaService := services.NewProgramaVisitaService(programaVisitaRepo, programaPredicacionRepo, grupoRepo, territorioRepo)
	programaVisitaHandler := handlers.NewProgramaVisitaHandler(programaVisitaService)

	// Initialize ProgramaVyM repo, service, handler
	programaVyMRepo := repositories.NewProgramaVyMRepository(db.Pool)
	programaVyMService := services.NewProgramaVyMService(programaVyMRepo)
	programaVyMHandler := handlers.NewProgramaVyMHandler(programaVyMService)

	// Initialize PublicadorVyM repo, service, handler
	publicadorVyMRepo := repositories.NewPublicadorVyMRepository(db.Pool)
	publicadorVyMService := services.NewPublicadorVyMService(publicadorVyMRepo)
	publicadorVyMHandler := handlers.NewPublicadorVyMHandler(publicadorVyMService, semanaRepo)

	// Initialize Publicador repo, service, handler
	publicadorRepo := repositories.NewPublicadorRepository(db.Pool)
	publicadorService := services.NewPublicadorService(publicadorRepo)
	publicadorHandler := handlers.NewPublicadorHandler(publicadorService)

	// Initialize DiscursoPublico repo, service, handler
	discursoPublicoRepo := repositories.NewDiscursoPublicoRepository(db.Pool)
	discursoPublicoService := services.NewDiscursoPublicoService(discursoPublicoRepo)
	discursoPublicoHandler := handlers.NewDiscursoPublicoHandler(discursoPublicoService)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtManager, userService)

	// Create Fiber app with explicit timeouts, upload body limit, and trusted proxy headers
	app := fiber.New(fiber.Config{
		ErrorHandler:            customErrorHandler(),
		ReadTimeout:             15 * time.Second,
		WriteTimeout:            15 * time.Second,
		IdleTimeout:             60 * time.Second,
		BodyLimit:               12 * 1024 * 1024,
		ProxyHeader:             fiber.HeaderXForwardedFor,
		EnableTrustedProxyCheck: true,
		TrustedProxies:          []string{"127.0.0.1", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"},
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${method} ${path} - ${latency}\n",
	}))
	app.Use(middleware.CORSMiddleware(cfg.FrontendURL))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "healthy",
			"service": "cong-alameda-backend",
		})
	})

	// Read access roles for operational modules and protected uploads.
	readRoles := []string{"SUPER_ADMIN", "SUPERINTENDENTE", "ANCIANO"}
	allReadRoles := []string{"SUPER_ADMIN", "SUPERINTENDENTE", "ANCIANO", "VISITANTE"}

	// Protected uploaded files: territory PDFs exclude VISITANTE; house photos allow allReadRoles.
	app.Get("/uploads/territorios/*", authMiddleware.Authenticate(), authMiddleware.RequireRole(readRoles...), newProtectedUploadHandler(filepath.Join(cfg.UploadDir, "territorios")))
	app.Get("/uploads/*", authMiddleware.Authenticate(), authMiddleware.RequireRole(allReadRoles...), newProtectedUploadHandler(cfg.UploadDir))

	// API routes
	api := app.Group("/api")

	// Auth routes (public)
	auth := api.Group("/auth")
	auth.Post("/login", authHandler.Login)
	auth.Post("/register", authHandler.Register)
	auth.Post("/recover-request", authHandler.RequestRecovery)
	auth.Post("/recover-password", authHandler.ResetPassword)

	// Protected routes
	protected := api.Group("", authMiddleware.Authenticate())

	// Auth protected routes
	protected.Get("/auth/me", authHandler.GetCurrentUser)

	// Casa routes
	casas := protected.Group("/casas")
	casas.Get("/", authMiddleware.RequireRole(readRoles...), casaHandler.List)
	casas.Get("/sectores", authMiddleware.RequireRole(readRoles...), casaHandler.GetSectores)
	casas.Get("/:id", authMiddleware.RequireRole(readRoles...), casaHandler.GetByID)
	casas.Post("/", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), casaHandler.Create)
	casas.Put("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), casaHandler.Update)
	casas.Post("/:id/foto", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), casaHandler.UploadFoto)
	casas.Delete("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), casaHandler.Delete)

	// Visita routes
	visitas := protected.Group("/visitas")
	visitas.Get("/", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE", "ANCIANO", "VISITANTE"), visitaHandler.List)
	visitas.Get("/stats", authMiddleware.RequireRole(readRoles...), visitaHandler.GetStats)
	visitas.Get("/:id", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE", "ANCIANO", "VISITANTE"), visitaHandler.GetByID)
	visitas.Post("/", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), visitaHandler.Create)
	visitas.Put("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), visitaHandler.Update)
	visitas.Delete("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), visitaHandler.Delete)

	// Notificacion routes
	notificaciones := protected.Group("/notificaciones")
	notificaciones.Get("/", notifHandler.List)
	notificaciones.Put("/:id/read", notifHandler.MarkAsRead)
	notificaciones.Put("/read-all", notifHandler.MarkAllAsRead)

	// User routes
	users := protected.Group("/users")
	users.Get("/", authMiddleware.RequireRole(readRoles...), userHandler.List)
	users.Get("/visitantes", authMiddleware.RequireRole(readRoles...), userHandler.GetVisitantes)
	users.Get("/:id", authMiddleware.RequireRole(readRoles...), userHandler.GetByID)
	users.Post("/", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), userHandler.Create)
	users.Put("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), userHandler.Update)
	users.Post("/:id/approve", authMiddleware.RequireRole("SUPER_ADMIN"), userHandler.Approve)
	users.Post("/:id/reject", authMiddleware.RequireRole("SUPER_ADMIN"), userHandler.Reject)
	users.Delete("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), userHandler.Delete)

	// Publicador routes
	publicadores := protected.Group("/publicadores")
	publicadores.Get("/", authMiddleware.RequireRole(readRoles...), publicadorHandler.List)
	publicadores.Get("/:id", authMiddleware.RequireRole(readRoles...), publicadorHandler.GetByID)
	publicadores.Post("/", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN", "ANCIANO"), publicadorHandler.Create)
	publicadores.Put("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN", "ANCIANO"), publicadorHandler.Update)
	publicadores.Delete("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN", "ANCIANO"), publicadorHandler.Delete)

	// ====== FASE 2 ROUTES ======

	// Grupo routes
	grupos := protected.Group("/grupos")
	grupos.Get("/", authMiddleware.RequireRole(readRoles...), grupoHandler.List)
	grupos.Get("/:id", authMiddleware.RequireRole(readRoles...), grupoHandler.GetByID)
	grupos.Post("/", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), grupoHandler.Create)
	grupos.Put("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), grupoHandler.Update)
	grupos.Delete("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), grupoHandler.Delete)

	// Territorio routes
	territorios := protected.Group("/territorios")
	territorios.Get("/", authMiddleware.RequireRole(readRoles...), territorioHandler.List)
	territorios.Post("/upload", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), territorioHandler.Upload)
	territorios.Get("/:id", authMiddleware.RequireRole(readRoles...), territorioHandler.GetByID)
	territorios.Get("/:id/descargar", authMiddleware.RequireRole(readRoles...), territorioHandler.Download)
	territorios.Get("/:id/previsualizar", authMiddleware.RequireRole(readRoles...), territorioHandler.Preview)
	territorios.Delete("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), territorioHandler.Delete)

	// Semana routes
	semanas := protected.Group("/semanas")
	semanas.Get("/", authMiddleware.RequireRole(readRoles...), semanaHandler.List)
	semanas.Get("/:id", authMiddleware.RequireRole(readRoles...), semanaHandler.GetByID)
	semanas.Post("/", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), semanaHandler.Create)
	semanas.Put("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), semanaHandler.Update)
	semanas.Delete("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), semanaHandler.Delete)
	semanas.Get("/:id/dias", authMiddleware.RequireRole(readRoles...), semanaHandler.GetDias)

	// Dia routes
	dias := protected.Group("/dias")
	dias.Put("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), semanaHandler.UpdateDia)

	// ====== FASE 3 ROUTES: Asignaciones Internas ======

	// Tipo asignacion routes
	tipos := protected.Group("/tipos-asignacion")
	tipos.Get("/", authMiddleware.RequireRole(readRoles...), asignacionHandler.GetTiposAsignacion)

	// Asignacion routes
	asignaciones := protected.Group("/asignaciones")
	asignaciones.Get("/", authMiddleware.RequireRole(readRoles...), asignacionHandler.GetByUser)
	asignaciones.Get("/semana/:semanaId", authMiddleware.RequireRole(readRoles...), asignacionHandler.GetBySemana)
	asignaciones.Post("/", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), asignacionHandler.Create)
	asignaciones.Post("/bulk", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), asignacionHandler.BulkCreate)
	asignaciones.Put("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), asignacionHandler.Update)
	asignaciones.Delete("/:id", authMiddleware.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"), asignacionHandler.Delete)

	// ====== PROGRAMA PREDICACION ROUTES ======

	// Programa de Predicación routes
	programas := protected.Group("/programas-predicacion")
	programas.Get("/", authMiddleware.RequireRole(readRoles...), programaPredicacionHandler.List)
	programas.Get("/:id", authMiddleware.RequireRole(readRoles...), programaPredicacionHandler.GetByID)
	programas.Post("/", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE"), programaPredicacionHandler.Create)
	programas.Put("/:id", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE"), programaPredicacionHandler.Update)
	programas.Delete("/:id", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE"), programaPredicacionHandler.Delete)

	// Programa de Visita routes
	visitasGroup := protected.Group("/programas-visita")
	visitasGroup.Get("/", authMiddleware.RequireRole(readRoles...), programaVisitaHandler.List)
	visitasGroup.Get("/by-fecha", authMiddleware.RequireRole(readRoles...), programaVisitaHandler.GetByFecha)
	visitasGroup.Post("/", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE"), programaVisitaHandler.Create)
	visitasGroup.Put("/:id", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE"), programaVisitaHandler.Update)
	visitasGroup.Delete("/:id", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE"), programaVisitaHandler.Delete)
	visitasGroup.Put("/:id/visited", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE"), programaVisitaHandler.SetVisited)

	// ====== PROGRAMA VIDA Y MINISTERIO ROUTES ======
	programasVyM := protected.Group("/programa-vym")
	programasVyM.Get("/semana/:semana_id", authMiddleware.RequireRole(readRoles...), programaVyMHandler.GetBySemana)
	programasVyM.Post("/semana/:semana_id", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE", "ANCIANO"), programaVyMHandler.Upsert)
	programasVyM.Delete("/:id", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE"), programaVyMHandler.Delete)

	// ====== PUBLICADORES VYM ROUTES ======
	publicadoresVyM := protected.Group("/publicadores-vym")
	publicadoresVyM.Get("/", authMiddleware.RequireRole(readRoles...), publicadorVyMHandler.List)
	publicadoresVyM.Get("/disponibilidad", authMiddleware.RequireRole(readRoles...), publicadorVyMHandler.GetDisponibilidad)
	publicadoresVyM.Post("/historial", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE"), publicadorVyMHandler.SyncHistorial)
	publicadoresVyM.Post("/", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE"), publicadorVyMHandler.Add)
	publicadoresVyM.Put("/:id", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE"), publicadorVyMHandler.Update)
	publicadoresVyM.Delete("/:id", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE"), publicadorVyMHandler.Delete)

	// ====== DISCURSOS PUBLICOS ROUTES ======
	discursosPublicos := protected.Group("/discursos-publicos")
	discursosPublicos.Get("/", authMiddleware.RequireRole(readRoles...), discursoPublicoHandler.List)
	discursosPublicos.Get("/:id", authMiddleware.RequireRole(readRoles...), discursoPublicoHandler.GetByID)
	discursosPublicos.Post("/", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE", "ANCIANO"), discursoPublicoHandler.Create)
	discursosPublicos.Put("/:id", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE", "ANCIANO"), discursoPublicoHandler.Update)
	discursosPublicos.Delete("/:id", authMiddleware.RequireRole("SUPER_ADMIN", "SUPERINTENDENTE"), discursoPublicoHandler.Delete)

	// Graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		log.Println("Gracefully shutting down...")
		_ = app.Shutdown()
	}()

	// Start server
	addr := ":" + cfg.Port
	log.Printf("Starting server on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// newProtectedUploadHandler serves files strictly within uploadDir with
// private caching, symlink containment, and path-traversal protection.
func newProtectedUploadHandler(uploadDir string) fiber.Handler {
	absRoot, err := filepath.Abs(uploadDir)
	if err != nil {
		absRoot = filepath.Clean(uploadDir)
	}
	if resolvedRoot, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = resolvedRoot
	}
	rootPrefix := absRoot + string(os.PathSeparator)

	return func(c *fiber.Ctx) error {
		relPath := c.Params("*")
		if relPath == "" || strings.Contains(relPath, "\x00") {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid_path"})
		}

		target := filepath.Clean(filepath.Join(absRoot, relPath))
		if target != absRoot && !strings.HasPrefix(target, rootPrefix) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
		}

		info, err := os.Stat(target)
		if err != nil {
			if os.IsNotExist(err) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not_found"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal_error"})
		}
		if info.IsDir() {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
		}

		resolvedTarget, err := filepath.EvalSymlinks(target)
		if err != nil || !strings.HasPrefix(resolvedTarget, rootPrefix) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
		}

		c.Set("Cache-Control", "private, max-age=300")
		c.Set("X-Content-Type-Options", "nosniff")
		return c.SendFile(resolvedTarget)
	}
}

// customErrorHandler returns a Fiber error handler that never exposes internal
// error details to clients; unexpected errors are logged server-side.
func customErrorHandler() fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		message := "Error interno del servidor"
		if e, ok := err.(*fiber.Error); ok {
			code = e.Code
			message = e.Message
		}
		if code >= fiber.StatusInternalServerError {
			log.Printf("Request error: %v", err)
			message = "Error interno del servidor"
		}
		return c.Status(code).JSON(fiber.Map{
			"error":   "internal_error",
			"message": message,
		})
	}
}
