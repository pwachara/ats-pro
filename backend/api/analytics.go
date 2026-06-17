package api

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

// HandleAnalytics returns recruitment analytics data.
// GET /api/custom/analytics/*
func HandleAnalytics(e *core.RequestEvent) error {
	return e.String(http.StatusOK, "analytics endpoint - not yet implemented")
}