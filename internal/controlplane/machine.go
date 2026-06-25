package controlplane

import (
	"context"
	"fmt"

	"github.com/cedar2025/xboard-node/internal/config"
	"github.com/cedar2025/xboard-node/internal/model"
	"github.com/cedar2025/xboard-node/internal/panel"
)

type MachinePanelControlPlane struct {
	client *panel.Client
	kcfg   config.KernelConfig
}

func NewMachinePanelControlPlane(client *panel.Client, kcfg config.KernelConfig) *MachinePanelControlPlane {
	return &MachinePanelControlPlane{
		client: client,
		kcfg:   kcfg,
	}
}

func (p *MachinePanelControlPlane) SupportsPolling() bool   { return true }
func (p *MachinePanelControlPlane) SupportsReporting() bool { return true }

func (p *MachinePanelControlPlane) Initial(ctx context.Context) (Bootstrap, error) {
	snapshot, err := p.fetchSnapshot(ctx, "initial")
	if err != nil {
		return Bootstrap{}, err
	}
	return Bootstrap{
		Config: snapshot.Config,
		Users:  snapshot.Users,
	}, nil
}

func (p *MachinePanelControlPlane) Poll(ctx context.Context) (Snapshot, error) {
	return p.fetchSnapshot(ctx, "poll")
}

func (p *MachinePanelControlPlane) fetchSnapshot(ctx context.Context, stage string) (Snapshot, error) {
	configSnapshot, err := p.client.GetConfig()
	if err != nil {
		return Snapshot{}, fmt.Errorf("machine %s config: %w", stage, err)
	}
	users, err := p.client.GetUsers()
	if err != nil {
		return Snapshot{}, fmt.Errorf("machine %s users: %w", stage, err)
	}
	select {
	case <-ctx.Done():
		return Snapshot{}, ctx.Err()
	default:
	}
	nodeSpec, err := model.NodeSpecFromPanelValidated(configSnapshot, p.kcfg)
	if err != nil {
		return Snapshot{}, fmt.Errorf("machine %s config normalize: %w", stage, err)
	}
	return Snapshot{Config: nodeSpec, Users: model.UserSpecsFromPanel(users)}, nil
}

func (p *MachinePanelControlPlane) Report(payload ReportPayload) error {
	return p.client.Report(
		payload.Traffic, payload.Alive, payload.Online,
		payload.CPU, payload.Mem, payload.Swap, payload.Disk,
		payload.Metrics,
	)
}

func (p *MachinePanelControlPlane) Metrics() APIMetrics {
	api := p.client.SnapshotMetrics()
	return APIMetrics{Success: api.Success, Failure: api.Failure}
}
