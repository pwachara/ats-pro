package api

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

// HandleApply processes a public candidate self-application.
// POST /api/custom/apply
func HandleApply(e *core.RequestEvent) error {
	return e.String(http.StatusOK, "apply endpoint - not yet implemented")
}