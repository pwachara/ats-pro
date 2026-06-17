package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/plugins/migratecmd"
	"github.com/pocketbase/pocketbase/tools/hook"

	"github.com/pwachara/ats-pro/backend/api"
	"github.com/pwachara/ats-pro/backend/hooks"
	"github.com/pwachara/ats-pro/backend/migrations"
)

func main() {
	app := pocketbase.New()

	// -------------------------------------------------------------------
	// Migrations: auto-run all collection and data migrations on startup
	// -------------------------------------------------------------------
	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		Dir:         filepath.Join(os.TempDir(), "pb_migrations"),
		Automigrate: true,
	})

	// Register all ATS collection migrations
	migrations.Register(app)

	// ---------------------------------------------------------------
	// Event hooks: wire up automation (screening, notifications, etc.)
	// ---------------------------------------------------------------
	hooks.Register(app)

	// ---------------------------------------------------------------
	// Custom API routes (served under /api/custom/)
	// ---------------------------------------------------------------
	app.OnServe().Bind(&hook.Handler[*core.ServeEvent]{
		Func: func(e *core.ServeEvent) error {
			router := e.Router

			// Public route: candidate self-apply (no auth required)
			router.POST("/api/custom/apply", api.HandleApply)

			// Protected routes: recruiter-only
			router.POST("/api/custom/evaluate/{id}", api.HandleEvaluate).
				Bind(apis.RequireAuth())
			router.POST("/api/custom/shortlist/{jobId}", api.HandleShortlist).
				Bind(apis.RequireAuth())
			router.GET("/api/custom/analytics/*", api.HandleAnalytics).
				Bind(apis.RequireAuth())
			router.GET("/api/custom/export/candidates/{jobId}", api.HandleExportCandidates).
				Bind(apis.RequireAuth())

			return nil
		},
	})

	// ---------------------------------------------------------------
	// Static file serving for the public careers portal from pb_public/
	// ---------------------------------------------------------------
	app.OnServe().Bind(&hook.Handler[*core.ServeEvent]{
		Func: func(e *core.ServeEvent) error {
			fs := http.FileServer(http.Dir("./pb_public"))
			e.Router.GET("/*", func(req *core.RequestEvent) error {
				fs.ServeHTTP(req.Response, req.Request)
				return nil
			})
			return nil
		},
	})

	// ---------------------------------------------------------------
	// Start the server
	// ---------------------------------------------------------------
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}