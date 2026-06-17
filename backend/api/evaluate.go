package api

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

// HandleEvaluate runs screening parameter evaluation for an application.
// POST /api/custom/evaluate/:id
func HandleEvaluate(e *core.RequestEvent) error {
	return e.String(http.StatusOK, "evaluate endpoint - not yet implemented")
}