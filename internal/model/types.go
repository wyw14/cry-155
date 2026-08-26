package model

import (
	"errors"
	"github.com/google/uuid"
	"time"
)

type CampaignState string

const (
	StateCharging      CampaignState = "charging"
	StateElectrolyzing CampaignState = "electrolyzing"
	StateHarvestReady  CampaignState = "harvest_ready"
	StateHarvesting    CampaignState = "harvesting"
	StateReleased      CampaignState = "released"
)

type CellState string

const (
	CellReady   CellState = "ready"
	CellActive  CellState = "active"
	CellLatched CellState = "latched"
	CellStopped CellState = "stopped"
)

type Campaign struct {
	ID        uuid.UUID
	Name      string
	State     CampaignState
	CellCount int
	StartedAt time.Time
	Revision  uint64
}
type Cell struct {
	ID      int
	Name    string
	State   CellState
	Current float64
	Epoch   uint64
	Latched bool
}
type Sample struct {
	ID         uuid.UUID
	CellID     int
	Copper     float64
	Acid       float64
	RecordedAt time.Time
	Raw        []byte
}
type CurrentPoint struct {
	At   time.Time
	Amps float64
}
type HarvestPlan struct {
	ID         uuid.UUID
	CampaignID uuid.UUID
	Cathodes   []string
	Weight     float64
	Frozen     bool
}
type Incident struct {
	ID       uuid.UUID
	CellID   int
	Severity string
	Message  string
	At       time.Time
	Resolved bool
}
type Event struct {
	ID         uuid.UUID
	Kind       string
	CampaignID uuid.UUID
	Payload    []byte
	At         time.Time
}

var ErrInvalidTransition = errors.New("invalid campaign transition")
var ErrCapacityUnavailable = errors.New("capacity unavailable")
var ErrTransientTemperature = errors.New("transient temperature deviation")
