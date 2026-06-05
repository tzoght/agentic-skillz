package main

import (
	"context"

	"github.com/tzoght/agentic-skillz/internal/config"
	"github.com/tzoght/agentic-skillz/internal/desktop"
	"github.com/tzoght/agentic-skillz/internal/doctor"
	"github.com/tzoght/agentic-skillz/internal/reconcile"
	"github.com/tzoght/agentic-skillz/internal/validate"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx     context.Context
	service *desktop.Service
}

func NewApp() *App {
	cfg := config.Load()
	return &App{service: desktop.NewService(cfg)}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.service.StartMonitoring()
}

func (a *App) GetOverview() (desktop.Overview, error) {
	return a.service.GetOverview()
}

func (a *App) GetDashboardState() (desktop.DashboardState, error) {
	return a.service.GetDashboardState()
}

func (a *App) ListSources() []desktop.SourceStatus {
	return a.service.ListSources()
}

func (a *App) ListArtifacts() ([]desktop.ArtifactDTO, error) {
	return a.service.ListArtifacts()
}

func (a *App) PreviewReconcile() (*reconcile.Plan, error) {
	return a.service.PreviewReconcile()
}

func (a *App) ApplyReconcile() (*reconcile.Plan, error) {
	return a.service.ApplyReconcile()
}

func (a *App) ApplyReconcileDashboard() (desktop.DashboardState, error) {
	return a.service.ApplyReconcileDashboard()
}

func (a *App) ApplyReconcileToToolsDashboard(toolIDs []string) (desktop.DashboardState, error) {
	return a.service.ApplyReconcileToToolsDashboard(toolIDs)
}

func (a *App) ApplyReconcileItemsDashboard(toolID string, itemIDs []string) (desktop.DashboardState, error) {
	return a.service.ApplyReconcileItemsDashboard(toolID, itemIDs)
}

func (a *App) SyncSources() (desktop.SyncResponse, error) {
	return a.service.SyncSources()
}

func (a *App) SyncSourcesDashboard() (desktop.DashboardState, error) {
	return a.service.SyncSourcesDashboard()
}

func (a *App) SyncSourcesToToolsDashboard(toolIDs []string) (desktop.DashboardState, error) {
	return a.service.SyncSourcesToToolsDashboard(toolIDs)
}

func (a *App) ApplyOnePasswordArtifactsToToolDashboard(toolID string, artifactKeys []string) (desktop.DashboardState, error) {
	return a.service.ApplyOnePasswordArtifactsToToolDashboard(toolID, artifactKeys)
}

func (a *App) ValidateCorpus() ([]validate.Issue, error) {
	return a.service.ValidateCorpus()
}

func (a *App) RunDoctor() (*doctor.Report, error) {
	return a.service.RunDoctor()
}

func (a *App) SignIn1Password() error {
	return a.service.SignIn1Password()
}

func (a *App) ListVaults() ([]desktop.VaultOption, error) {
	return a.service.ListVaults()
}

func (a *App) SaveVault(name string) error {
	return a.service.SaveVault(name)
}

func (a *App) SaveVaultDashboard(name string) (desktop.DashboardState, error) {
	return a.service.SaveVaultDashboard(name)
}

func (a *App) SaveConfig(editable config.EditableConfig) error {
	return a.service.SaveConfig(editable)
}

func (a *App) SaveConfigDashboard(editable config.EditableConfig) (desktop.DashboardState, error) {
	return a.service.SaveConfigDashboard(editable)
}

func (a *App) SearchItems() ([]desktop.SearchItem, error) {
	return a.service.SearchItems()
}

func (a *App) ScanNow() desktop.MonitorStatus {
	return a.service.ScanNow("manual")
}

func (a *App) ScanDashboard() (desktop.DashboardState, error) {
	return a.service.ScanDashboard()
}

func (a *App) MonitorStatus() desktop.MonitorStatus {
	return a.service.MonitorStatus()
}

func (a *App) PreviewPushToSource(sourceID string) ([]desktop.PushOperation, error) {
	return a.service.PreviewPushToSource(sourceID)
}

func (a *App) ApplyPushToSource(sourceID string, ids []string) (desktop.DashboardState, error) {
	return a.service.ApplyPushToSource(sourceID, ids)
}

func (a *App) SelectLocalDir(current string) (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Choose local artifact directory",
		DefaultDirectory: current,
	})
}
