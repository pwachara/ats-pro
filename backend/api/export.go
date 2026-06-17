package api

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

// HandleExportCandidates exports candidates for a job as CSV.
// GET /api/custom/export/candidates/:jobId
func HandleExportCandidates(e *core.RequestEvent) error {
	return e.String(http.StatusOK, "export endpoint - not yet implemented")
}