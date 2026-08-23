package console

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"farmctl/internal/audit"
	"farmctl/internal/climate"
	"farmctl/internal/device"
	"farmctl/internal/greenhouse"
	"farmctl/internal/irrigation"
	"farmctl/internal/ns"
)

// ListGreenhouses returns the current state of every greenhouse. The view is
// rendered from the live greenhouse records on durable storage, so a state
// change is visible on the next query instead of waiting for the startup
// snapshot to be rebuilt. The in-memory snapshot is reserved for the overview.
func (s *Server) ListGreenhouses(zoneID string) ([]GreenhouseView, error) {
	all, err := s.greenhouses.List(zoneID)
	if err != nil {
		return nil, err
	}
	return s.viewsFromList(all), nil
}

func (s *Server) viewsFromList(all []greenhouse.Greenhouse) []GreenhouseView {
	out := make([]GreenhouseView, 0, len(all))
	for _, g := range all {
		park, zone, err := s.ns.Lookup(g.ParkID, g.ZoneID)
		if err != nil {
			park, zone = ns.ParkView{}, ns.ZoneView{}
		}
		out = append(out, GreenhouseView{
			ID:          g.ID,
			Name:        g.Name,
			Model:       g.Model,
			Park:        park.Name,
			Zone:        zone.Name,
			State:       string(g.State),
			CapacitySQM: g.CapacitySQM,
			SensorCount: g.SensorCount,
			UpdatedAt:   g.UpdatedAt,
		})
	}
	return out
}

// SnapshotGreenhouses returns the overview snapshot of every greenhouse.
func (s *Server) SnapshotGreenhouses() []GreenhouseView {
	return s.viewsFromList(s.greenhouses.Snapshot())
}

// ChangeState switches a greenhouse state after the durable device record.
func (s *Server) ChangeState(greenhouseID, next string) error {
	return s.greenhouses.SetState(greenhouseID, greenhouse.State(next), func() error {
		return s.climate.RecordDevice(climate.DeviceRecord{
			ID:           uuid.NewString(),
			GreenhouseID: greenhouseID,
			Kind:         "state",
			Detail:       fmt.Sprintf("state -> %s", next),
			RecordedAt:   s.clock.Now(),
		})
	})
}

func (s *Server) handleListGreenhouses(w http.ResponseWriter, req *http.Request) {
	views, err := s.ListGreenhouses(queryStr(req, "zone"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, views)
}

type registerGreenhouseRequest struct {
	Name        string `json:"name"`
	Model       string `json:"model"`
	ParkID      string `json:"park_id"`
	ZoneID      string `json:"zone_id"`
	CapacitySQM int    `json:"capacity_sqm"`
	SensorCount int    `json:"sensor_count"`
}

func (s *Server) handleRegisterGreenhouse(w http.ResponseWriter, req *http.Request) {
	var input registerGreenhouseRequest
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	g, err := s.greenhouses.Register(input.Name, input.Model, input.ParkID, input.ZoneID, input.CapacitySQM, input.SensorCount)
	if err != nil {
		_ = s.audit.RecordFailure(audit.Event{
			ID:           uuid.NewString(),
			Type:         "greenhouse_register_failed",
			GreenhouseID: "",
			Message:      err.Error(),
			At:           s.clock.Now(),
		})
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.ns.AssignGreenhouse(g.ZoneID, g.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := s.quota.Configure(g.ID, input.SensorCount); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := s.quota.Add(g.ID, input.SensorCount); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

type changeStateRequest struct {
	State string `json:"state"`
}

func (s *Server) handleChangeState(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	var input changeStateRequest
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.ChangeState(id, input.State); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"state": input.State})
}

func (s *Server) handleListDevices(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	devices, err := s.devices.ListActuators(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, devices)
}

type deviceStateRequest struct {
	Action string `json:"action"`
}

func (s *Server) handleDeviceState(w http.ResponseWriter, req *http.Request) {
	ghID := chi.URLParam(req, "id")
	deviceID := chi.URLParam(req, "deviceID")
	var input deviceStateRequest
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	rec, err := s.devices.Execute(ghID, deviceID, device.Action(input.Action))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if _, err := s.greenhouses.SetDeviceState(deviceID, string(input.Action)); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) handleAttachments(w http.ResponseWriter, req *http.Request) {
	ghID := chi.URLParam(req, "id")
	devices, err := s.greenhouses.ListDevices(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, devices)
}

func (s *Server) handleDeviceRecords(w http.ResponseWriter, req *http.Request) {
	ghID := chi.URLParam(req, "id")
	records, err := s.climate.ListDeviceRecords(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (s *Server) handleExecutions(w http.ResponseWriter, req *http.Request) {
	ghID := chi.URLParam(req, "id")
	records, err := s.devices.ListRecords(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (s *Server) handleFindGreenhouse(w http.ResponseWriter, req *http.Request) {
	name := queryStr(req, "name")
	g, err := s.greenhouses.FindByName(name)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (s *Server) handleGreenhouseSnapshot(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, s.SnapshotGreenhouses())
}

func (s *Server) handleListReadings(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	readings, err := s.climate.ListReadings(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	out := make([]ReadingView, 0, len(readings))
	for _, r := range readings {
		out = append(out, ReadingView{
			Seq:          r.Seq,
			TempC:        r.TempC,
			Humidity:     r.Humidity,
			LightLux:     r.LightLux,
			SoilMoisture: r.SoilMoisture,
			CollectedAt:  r.CollectedAt,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

type sampleRequest struct {
	GreenhouseID string  `json:"greenhouse_id"`
	TempC        float64 `json:"temp_c"`
	Humidity     float64 `json:"humidity"`
	LightLux     float64 `json:"light_lux"`
	SoilMoisture float64 `json:"soil_moisture"`
}

func (s *Server) handleSample(w http.ResponseWriter, req *http.Request) {
	var input sampleRequest
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	r, err := s.climate.Sample(input.GreenhouseID, input.TempC, input.Humidity, input.LightLux, input.SoilMoisture)
	if err != nil {
		_ = s.audit.RecordFailure(audit.Event{
			ID:           uuid.NewString(),
			Type:         "sample_failed",
			GreenhouseID: input.GreenhouseID,
			Message:      err.Error(),
			At:           s.clock.Now(),
		})
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, r)
}

func (s *Server) handleCursor(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	cursor, err := s.climate.CursorPosition(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, cursor)
}

func (s *Server) handleUploadCursor(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	cursor, err := s.climate.UploadCursorPosition(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, cursor)
}

func (s *Server) handleListAcks(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	acks, err := s.climate.ListAcks(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, acks)
}

type uploadRequest struct {
	GreenhouseID string `json:"greenhouse_id"`
	Segment      string `json:"segment"`
	Seqs         []int  `json:"seqs"`
}

func (s *Server) handleUpload(w http.ResponseWriter, req *http.Request) {
	var input uploadRequest
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.climate.Upload(input.GreenhouseID, input.Segment, input.Seqs); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"uploaded": input.Segment})
}

func (s *Server) handleListRules(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	rules, err := s.climate.ListRules(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	out := make([]RuleView, 0, len(rules))
	for _, r := range rules {
		out = append(out, RuleView{
			ID:              r.ID,
			Version:         r.Version,
			SoilMoistureMin: r.SoilMoistureMin,
			TempMax:         r.TempMax,
			PublishedAt:     r.PublishedAt,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

type ruleRequest struct {
	GreenhouseID    string  `json:"greenhouse_id"`
	ID              string  `json:"id"`
	Version         int     `json:"version"`
	SoilMoistureMin float64 `json:"soil_moisture_min"`
	TempMax         float64 `json:"temp_max"`
}

func (s *Server) handlePublishClimateRule(w http.ResponseWriter, req *http.Request) {
	var input ruleRequest
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	rule, err := s.climate.PublishRule(climate.Rule{
		ID:              input.ID,
		GreenhouseID:    input.GreenhouseID,
		Version:         input.Version,
		SoilMoistureMin: input.SoilMoistureMin,
		TempMax:         input.TempMax,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, rule)
}

func (s *Server) handleListWindows(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	windows, err := s.climate.ListWindows(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	out := make([]WindowView, 0, len(windows))
	for _, w := range windows {
		out = append(out, WindowView{
			ID:       w.ID,
			Period:   w.Period,
			State:    string(w.State),
			Start:    w.Start,
			End:      w.End,
			ClosedAt: w.ClosedAt,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCloseWindow(w http.ResponseWriter, req *http.Request) {
	winID := chi.URLParam(req, "id")
	if err := s.climate.CloseWindow(winID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"closed": winID})
}

func (s *Server) handleAggregate(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	period := queryStr(req, "period")
	sum, err := s.climate.Aggregate(ghID, period)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, sum)
}

func (s *Server) handlePublishIrrigationRule(w http.ResponseWriter, req *http.Request) {
	var input ruleRequest
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	rule, err := s.irrigation.PublishRule(input.GreenhouseID, input.SoilMoistureMin, input.TempMax)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, rule)
}

func (s *Server) handleEvaluate(w http.ResponseWriter, req *http.Request) {
	var input irrigation.EvaluateRequest
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	v, err := s.irrigation.Evaluate(input)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleSchedule(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	items, err := s.irrigation.BuildSchedule(ghID, queryInt(req, "slots", 8))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleVerdicts(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	verdicts, err := s.irrigation.ListVerdicts(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, verdicts)
}

func (s *Server) handleListJobs(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	jobs, err := s.fertigation.ListJobs(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, jobs)
}

type jobRequest struct {
	GreenhouseID string  `json:"greenhouse_id"`
	Crop         string  `json:"crop"`
	VolumeL      float64 `json:"volume_l"`
}

func (s *Server) handleCreateJob(w http.ResponseWriter, req *http.Request) {
	var input jobRequest
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	job, err := s.fertigation.CreateJob(input.GreenhouseID, input.Crop, input.VolumeL)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if _, err := s.fertigation.SendNotice(job.ID, "sms"); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, job)
}

func (s *Server) handleListNotices(w http.ResponseWriter, req *http.Request) {
	jobID := chi.URLParam(req, "id")
	notices, err := s.fertigation.ListNotices(jobID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, notices)
}

func (s *Server) handleConfirmNotice(w http.ResponseWriter, req *http.Request) {
	noticeID := chi.URLParam(req, "id")
	rec, err := s.fertigation.ConfirmNotice(noticeID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

type retryRequest struct {
	JobID string `json:"job_id"`
}

func (s *Server) handleRetry(w http.ResponseWriter, req *http.Request) {
	var input retryRequest
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	sent, err := s.fertigation.RetryPending(input.JobID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	total, err := s.fertigation.NoticeCount(input.JobID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"sent": sent, "notices": total})
}

func (s *Server) handleListBatches(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	batches, err := s.harvest.ListBatches(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	out := make([]BatchView, 0, len(batches))
	for _, b := range batches {
		out = append(out, BatchView{
			ID:       b.ID,
			Crop:     b.Crop,
			Variety:  b.Variety,
			WeightKG: b.WeightKG,
			PickedAt: b.PickedAt,
			Stored:   b.Stored,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

type batchRequest struct {
	GreenhouseID string    `json:"greenhouse_id"`
	Crop         string    `json:"crop"`
	Variety      string    `json:"variety"`
	WeightKG     float64   `json:"weight_kg"`
	PickedAt     time.Time `json:"picked_at"`
}

func (s *Server) handleStoreBatch(w http.ResponseWriter, req *http.Request) {
	var input batchRequest
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	b, err := s.harvest.Create(input.GreenhouseID, input.Crop, input.Variety, input.WeightKG, input.PickedAt)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	stored, err := s.harvest.Store(b)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := s.harvest.AddStock(stored.GreenhouseID, stored.Crop, stored.WeightKG); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, stored)
}

func (s *Server) handleInventory(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	items, err := s.harvest.StockSummary(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleBatchFile(w http.ResponseWriter, req *http.Request) {
	batchID := chi.URLParam(req, "id")
	b, err := s.harvest.LoadBatchFile(batchID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleHarvestSummary(w http.ResponseWriter, req *http.Request) {
	period := queryStr(req, "period")
	if period == "" {
		period = time.Now().Format("2006-W02")
	}
	sum, err := s.harvest.WeeklySummary(period)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, sum)
}

type quotaRequest struct {
	GreenhouseID string `json:"greenhouse_id"`
	Limit        int    `json:"limit"`
}

func (s *Server) handleConfigureQuota(w http.ResponseWriter, req *http.Request) {
	var input quotaRequest
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.quota.Configure(input.GreenhouseID, input.Limit); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"configured": input.GreenhouseID})
}

func (s *Server) handleQuotaStatus(w http.ResponseWriter, req *http.Request) {
	ghID := chi.URLParam(req, "gh")
	limit, err := s.quota.Limit(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	current, err := s.quota.Current(ghID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, QuotaView{Limit: limit, Current: current})
}

func (s *Server) handleAuditEvents(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	events, err := s.audit.List(ghID, queryInt(req, "limit", 100))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (s *Server) handleAuditSummary(w http.ResponseWriter, req *http.Request) {
	ghID := queryStr(req, "gh")
	count, err := s.audit.CountSuccess(ghID, "sample_collected")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"sample_success": count})
}

func (s *Server) handleListParks(w http.ResponseWriter, req *http.Request) {
	parks, err := s.ns.ListParks()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, parks)
}

func (s *Server) handleRegisterPark(w http.ResponseWriter, req *http.Request) {
	var p ns.Park
	if err := readJSON(req, &p); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.ns.RegisterPark(p); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleRegisterZone(w http.ResponseWriter, req *http.Request) {
	var z ns.Zone
	if err := readJSON(req, &z); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.ns.RegisterZone(z); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, z)
}

func (s *Server) handleAssignGreenhouse(w http.ResponseWriter, req *http.Request) {
	zoneID := chi.URLParam(req, "id")
	var input struct {
		GreenhouseID string `json:"greenhouse_id"`
	}
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	has, err := s.ns.HasGreenhouse(zoneID, input.GreenhouseID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if has {
		writeJSON(w, http.StatusOK, map[string]string{"assigned": input.GreenhouseID})
		return
	}
	if err := s.ns.AssignGreenhouse(zoneID, input.GreenhouseID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"assigned": input.GreenhouseID})
}

func (s *Server) handleRemoveGreenhouse(w http.ResponseWriter, req *http.Request) {
	zoneID := chi.URLParam(req, "id")
	var input struct {
		GreenhouseID string `json:"greenhouse_id"`
	}
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.ns.RemoveGreenhouse(zoneID, input.GreenhouseID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"removed": input.GreenhouseID})
}

func (s *Server) handleBuildReport(w http.ResponseWriter, req *http.Request) {
	var input struct {
		WindowID string `json:"window_id"`
	}
	if err := readJSON(req, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	r, err := s.report.BuildWeekly(input.WindowID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, r)
}

func (s *Server) handleGetReport(w http.ResponseWriter, req *http.Request) {
	winID := chi.URLParam(req, "winID")
	r, err := s.report.LoadReport(winID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, r)
}

func (s *Server) handleOverview(w http.ResponseWriter, req *http.Request) {
	parks, err := s.ns.ListParks()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	houses, err := s.greenhouses.List("")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	tree, err := s.ns.Tree()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	readings := 0
	batches := 0
	for _, g := range houses {
		rs, err := s.climate.ListReadings(g.ID)
		if err == nil {
			readings += len(rs)
		}
		bs, err := s.harvest.ListBatches(g.ID)
		if err == nil {
			batches += len(bs)
		}
	}
	writeJSON(w, http.StatusOK, OverviewView{
		ParkCount:   len(parks),
		Greenhouses: len(houses),
		Readings:    readings,
		Batches:     batches,
		Tree:        tree,
	})
}
