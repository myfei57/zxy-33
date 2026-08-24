package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// NewRouter wires every console page and API route.
func (s *Server) NewRouter() http.Handler {
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		writeHTML(w, s.IndexPage())
	})
	r.Get("/greenhouses", func(w http.ResponseWriter, req *http.Request) {
		writeHTML(w, s.GreenhousesPage())
	})
	r.Get("/climate", func(w http.ResponseWriter, req *http.Request) {
		writeHTML(w, s.ClimatePage(req.URL.Query().Get("gh")))
	})
	r.Get("/harvest", func(w http.ResponseWriter, req *http.Request) {
		writeHTML(w, s.HarvestPage())
	})
	r.Get("/audit", func(w http.ResponseWriter, req *http.Request) {
		writeHTML(w, s.AuditPage(req.URL.Query().Get("gh")))
	})

	r.Get("/api/overview", s.handleOverview)
	r.Get("/api/greenhouses", s.handleListGreenhouses)
	r.Post("/api/greenhouses", s.handleRegisterGreenhouse)
	r.Get("/api/greenhouses/snapshot", s.handleGreenhouseSnapshot)
	r.Get("/api/greenhouses/by-name", s.handleFindGreenhouse)
	r.Post("/api/greenhouses/{id}/state", s.handleChangeState)
	r.Get("/api/greenhouses/{id}/devices", s.handleListDevices)
	r.Get("/api/greenhouses/{id}/attachments", s.handleAttachments)
	r.Get("/api/greenhouses/{id}/records", s.handleDeviceRecords)
	r.Get("/api/greenhouses/{id}/executions", s.handleExecutions)
	r.Post("/api/greenhouses/{id}/devices/{deviceID}/state", s.handleDeviceState)

	r.Get("/api/climate/readings", s.handleListReadings)
	r.Post("/api/climate/sample", s.handleSample)
	r.Get("/api/climate/cursor", s.handleCursor)
	r.Get("/api/climate/upload-cursor", s.handleUploadCursor)
	r.Post("/api/climate/upload", s.handleUpload)
	r.Get("/api/climate/acks", s.handleListAcks)
	r.Get("/api/climate/rules", s.handleListRules)
	r.Post("/api/climate/rules", s.handlePublishClimateRule)
	r.Get("/api/climate/windows", s.handleListWindows)
	r.Post("/api/climate/windows/{id}/close", s.handleCloseWindow)
	r.Get("/api/climate/aggregate", s.handleAggregate)

	r.Post("/api/irrigation/rules", s.handlePublishIrrigationRule)
	r.Post("/api/irrigation/evaluate", s.handleEvaluate)
	r.Get("/api/irrigation/schedule", s.handleSchedule)
	r.Get("/api/irrigation/verdicts", s.handleVerdicts)

	r.Get("/api/fertigation/jobs", s.handleListJobs)
	r.Post("/api/fertigation/jobs", s.handleCreateJob)
	r.Get("/api/fertigation/jobs/{id}/notices", s.handleListNotices)
	r.Post("/api/fertigation/notices/{id}/confirm", s.handleConfirmNotice)
	r.Post("/api/fertigation/retry", s.handleRetry)

	r.Get("/api/harvest/batches", s.handleListBatches)
	r.Get("/api/harvest/batches/{id}/file", s.handleBatchFile)
	r.Post("/api/harvest/batches", s.handleStoreBatch)
	r.Get("/api/harvest/inventory", s.handleInventory)
	r.Get("/api/harvest/summary", s.handleHarvestSummary)

	r.Post("/api/quota", s.handleConfigureQuota)
	r.Get("/api/quota/{gh}", s.handleQuotaStatus)

	r.Get("/api/audit/events", s.handleAuditEvents)
	r.Get("/api/audit/summary", s.handleAuditSummary)

	r.Get("/api/ns/parks", s.handleListParks)
	r.Post("/api/ns/parks", s.handleRegisterPark)
	r.Post("/api/ns/zones", s.handleRegisterZone)
	r.Post("/api/ns/zones/{id}/greenhouses", s.handleAssignGreenhouse)
	r.Post("/api/ns/zones/{id}/greenhouses/remove", s.handleRemoveGreenhouse)

	r.Post("/api/report/weekly", s.handleBuildReport)
	r.Get("/api/report/weekly/{winID}", s.handleGetReport)

	return r
}
