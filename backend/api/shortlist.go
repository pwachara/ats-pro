package api

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

// HandleShortlist generates a shortlist of qualified candidates for a job.
// POST /api/custom/shortlist/:jobId
func HandleShortlist(e *core.RequestEvent) error {
	return e.String(http.StatusOK, "shortlist endpoint - not yet implemented")
}