package migrations

import "github.com/pocketbase/pocketbase"

// Register registers all ATS collection migrations with the PocketBase app.
// Each collection is created if it does not already exist.
func Register(app *pocketbase.PocketBase) {
	// Collection definitions will be added in future tasks.
	//
	// Expected collections:
	//   companies, jobs, candidates, applications, application_stages,
	//   screening_parameters, screening_templates, interviews,
	//   evaluations, comments, notifications, activity_logs
	//
	// Usage (once defined):
	//   app.OnServe().Bind(...) or migratecmd.MustRegister(...)
}