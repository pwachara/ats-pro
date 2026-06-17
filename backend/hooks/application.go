package hooks

import "github.com/pocketbase/pocketbase"

// Register registers all ATS event hooks with the PocketBase app.
// Hooks will be added in future tasks for:
//   - Auto-evaluation on new applications
//   - Stage change history and notifications
//   - Interview scheduling and mention notifications
func Register(app *pocketbase.PocketBase) {
	// Hooks will be registered here as the system grows.
	//
	// Example:
	//   app.OnRecordAfterCreateRequest("applications").Add(func(e *core.RecordEvent) error { ... })
	//   app.OnRecordAfterUpdateRequest("applications").Add(func(e *core.RecordEvent) error { ... })
}