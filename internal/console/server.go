package console

import (
	"farmctl/internal/audit"
	"farmctl/internal/climate"
	"farmctl/internal/clock"
	"farmctl/internal/device"
	"farmctl/internal/fertigation"
	"farmctl/internal/greenhouse"
	"farmctl/internal/harvest"
	"farmctl/internal/irrigation"
	"farmctl/internal/ns"
	"farmctl/internal/quota"
	"farmctl/internal/report"
	"farmctl/internal/store"
)

// Server bundles every FarmCtl service behind the console HTTP API.
type Server struct {
	store       *store.Root
	clock       clock.Clock
	ns          *ns.Service
	greenhouses *greenhouse.Service
	climate     *climate.Service
	irrigation  *irrigation.Service
	fertigation *fertigation.Service
	harvest     *harvest.Service
	quota       *quota.Service
	audit       *audit.Service
	devices     *device.Service
	report      *report.Service
}

// New assembles the console server around the given services.
func New(
	root *store.Root,
	clk clock.Clock,
	namespaces *ns.Service,
	houses *greenhouse.Service,
	climateSvc *climate.Service,
	irrigationSvc *irrigation.Service,
	fertigationSvc *fertigation.Service,
	harvestSvc *harvest.Service,
	quotaSvc *quota.Service,
	auditSvc *audit.Service,
	deviceSvc *device.Service,
	reportSvc *report.Service,
) *Server {
	return &Server{
		store:       root,
		clock:       clk,
		ns:          namespaces,
		greenhouses: houses,
		climate:     climateSvc,
		irrigation:  irrigationSvc,
		fertigation: fertigationSvc,
		harvest:     harvestSvc,
		quota:       quotaSvc,
		audit:       auditSvc,
		devices:     deviceSvc,
		report:      reportSvc,
	}
}
