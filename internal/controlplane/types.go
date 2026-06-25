package controlplane

import (
	"context"

	"github.com/cedar2025/xboard-node/internal/model"
)

type APIMetrics struct {
	Success uint64
	Failure uint64
}

type Bootstrap struct {
	PushInterval int
	PullInterval int
	Config       *model.NodeSpec
	Users        []model.UserSpec
}

type Snapshot struct {
	Config *model.NodeSpec
	Users  []model.UserSpec
}

type ReportPayload struct {
	Traffic map[int][2]int64
	Alive   map[int][]string
	Online  map[int]int
	CPU     float64
	Mem     [2]uint64
	Swap    [2]uint64
	Disk    [2]uint64
	Metrics map[string]interface{}
}

type Source interface {
	Initial(ctx context.Context) (Bootstrap, error)
	Poll(ctx context.Context) (Snapshot, error)
	Metrics() APIMetrics
	SupportsPolling() bool
}

type Sink interface {
	Report(payload ReportPayload) error
	SupportsReporting() bool
}

type ControlPlane interface {
	Source
	Sink
}
