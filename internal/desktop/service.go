package desktop

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/tzoght/agentic-skillz/internal/artifacts"
	"github.com/tzoght/agentic-skillz/internal/config"
	"github.com/tzoght/agentic-skillz/internal/doctor"
	"github.com/tzoght/agentic-skillz/internal/install"
	"github.com/tzoght/agentic-skillz/internal/op"
	"github.com/tzoght/agentic-skillz/internal/reconcile"
	skillzsync "github.com/tzoght/agentic-skillz/internal/sync"
	"github.com/tzoght/agentic-skillz/internal/validate"
)

type Service struct {
	cfg        *config.Config
	mu         sync.Mutex
	monitor    MonitorStatus
	cancelScan chan struct{}
}

type Overview struct {
	Vault        string                   `json:"vault"`
	RepoDir      string                   `json:"repoDir"`
	OPSignedIn   bool                     `json:"opSignedIn"`
	Sources      []SourceStatus           `json:"sources"`
	Artifact     ArtifactCounts           `json:"artifact"`
	Targets      []TargetStatus           `json:"targets"`
	Reconcile    map[reconcile.Action]int `json:"reconcile"`
	Validation   ValidationSummary        `json:"validation"`
	Capabilities []Capability             `json:"capabilities"`
	Config       ConfigInfo               `json:"config"`
	Monitor      MonitorStatus            `json:"monitor"`
}

type Capability struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

type SourceStatus struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Enabled     bool   `json:"enabled"`
	Healthy     bool   `json:"healthy"`
	Count       int    `json:"count"`
	Description string `json:"description"`
	Error       string `json:"error,omitempty"`
}

type TargetStatus struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
	InSync  int    `json:"inSync"`
	Missing int    `json:"missing"`
	Changed int    `json:"changed"`
	Extra   int    `json:"extra"`
	HomeDir string `json:"homeDir"`
	Healthy bool   `json:"healthy"`
	Exists  bool   `json:"exists"`
}

type ArtifactCounts struct {
	Skills   int `json:"skills"`
	Commands int `json:"commands"`
	Rules    int `json:"rules"`
	Total    int `json:"total"`
}

type ValidationSummary struct {
	Issues int `json:"issues"`
}

type ArtifactDTO struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Content     string `json:"content"`
	ContentHash string `json:"contentHash"`
	ContentMD5  string `json:"contentMd5"`
	SharedPath  string `json:"sharedPath"`
	ClaudePath  string `json:"claudePath"`
	CursorPath  string `json:"cursorPath"`
}

type ConfigInfo struct {
	Path                   string                `json:"path"`
	Loaded                 bool                  `json:"loaded"`
	LocalDir               string                `json:"localDir"`
	Tools                  []ToolConfig          `json:"tools"`
	Editable               config.EditableConfig `json:"editable"`
	MonitoringEnabled      bool                  `json:"monitoringEnabled"`
	MonitoringInterval     string                `json:"monitoringInterval"`
	MonitoringWatchEnabled bool                  `json:"monitoringWatchEnabled"`
}

type ToolConfig struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
	HomeDir string `json:"homeDir"`
	Exists  bool   `json:"exists"`
}

type MonitorStatus struct {
	Enabled     bool   `json:"enabled"`
	Watching    bool   `json:"watching"`
	LastScan    string `json:"lastScan"`
	NextScan    string `json:"nextScan"`
	Interval    string `json:"interval"`
	DriftCount  int    `json:"driftCount"`
	LastTrigger string `json:"lastTrigger"`
}

type VaultOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type SearchItem struct {
	Name         string            `json:"name"`
	Kind         string            `json:"kind"`
	Tool         string            `json:"tool"`
	Source       string            `json:"source"`
	Target       string            `json:"target"`
	Path         string            `json:"path"`
	FullPath     string            `json:"fullPath"`
	State        string            `json:"state"`
	ContentMD5   string            `json:"contentMd5"`
	ContentHash  string            `json:"contentHash"`
	RenderedMD5  map[string]string `json:"renderedMd5,omitempty"`
	InstalledMD5 string            `json:"installedMd5"`
}

type SyncResponse struct {
	Changed int      `json:"changed"`
	Changes []string `json:"changes"`
	Skipped []string `json:"skipped"`
}

type DashboardState struct {
	Overview   Overview           `json:"overview"`
	Artifacts  []ArtifactDTO      `json:"artifacts"`
	Plan       *reconcile.Plan    `json:"plan"`
	Search     []SearchItem       `json:"search"`
	PushPlan   []PushOperation    `json:"pushPlan"`
	LocalItems []LocalArtifactDTO `json:"localItems"`
}

type dashboardData struct {
	artifacts []artifacts.Artifact
	entries   []install.Entry
	remote    []op.Item
	remoteErr error
	signedIn  bool
}

type LocalArtifactDTO struct {
	Tool        string `json:"tool"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Path        string `json:"path"`
	FullPath    string `json:"fullPath"`
	ContentMD5  string `json:"contentMd5"`
	ContentHash string `json:"contentHash"`
	Content     string `json:"content"`
}

type PushAction string

const (
	PushCreate   PushAction = "create"
	PushUpdate   PushAction = "update"
	PushSkip     PushAction = "skip"
	PushConflict PushAction = "conflict"
)

type PushOperation struct {
	ID        string     `json:"id"`
	SourceID  string     `json:"sourceId"`
	Tool      string     `json:"tool"`
	Kind      string     `json:"kind"`
	Name      string     `json:"name"`
	Title     string     `json:"title"`
	Path      string     `json:"path"`
	FullPath  string     `json:"fullPath"`
	Action    PushAction `json:"action"`
	State     string     `json:"state"`
	SourceMD5 string     `json:"sourceMd5"`
	LocalMD5  string     `json:"localMd5"`
	Content   string     `json:"content"`
	Message   string     `json:"message,omitempty"`
}

func NewService(cfg *config.Config) *Service {
	s := &Service{cfg: cfg}
	s.ScanNow("startup")
	return s
}

func (s *Service) GetDashboardState() (DashboardState, error) {
	data, err := s.loadDashboardData()
	if err != nil {
		return DashboardState{}, err
	}

	plan := reconcile.FromInstallEntries(data.entries)
	localArtifacts, err := s.localMachineArtifacts()
	if err != nil {
		return DashboardState{}, err
	}
	remoteArtifacts := onePasswordArtifactsByTitle(data.remote)
	pushPlan := []PushOperation{}
	if s.cfg.OnePassword.Enabled && data.signedIn && data.remoteErr == nil {
		pushPlan = buildPushPlan("1password", localArtifacts, remoteArtifacts)
	}

	return DashboardState{
		Overview:   s.buildOverview(data, plan),
		Artifacts:  artifactDTOs(data.artifacts, s.cfg.RepoDir),
		Plan:       plan,
		Search:     s.buildSearchItems(data),
		PushPlan:   pushPlan,
		LocalItems: localArtifactDTOs(localArtifacts),
	}, nil
}

func (s *Service) loadDashboardData() (dashboardData, error) {
	arts, err := artifacts.LoadFromDisk(s.cfg.RepoDir)
	if err != nil {
		return dashboardData{}, err
	}
	entries, err := install.New(s.cfg).Diff(s.cfg.Tools)
	if err != nil {
		return dashboardData{}, err
	}
	client := op.NewClient(s.cfg.Vault, s.cfg.Item)
	data := dashboardData{
		artifacts: arts,
		entries:   entries,
		signedIn:  client.IsSignedIn(),
	}
	if s.cfg.OnePassword.Enabled && data.signedIn {
		data.remote, data.remoteErr = client.GetSecureNotes()
	}
	return data, nil
}

func (s *Service) buildOverview(data dashboardData, plan *reconcile.Plan) Overview {
	issues := validate.Validate(data.artifacts)
	return Overview{
		Vault:        s.cfg.Vault,
		RepoDir:      s.cfg.RepoDir,
		OPSignedIn:   data.signedIn,
		Sources:      s.buildSources(data),
		Artifact:     countArtifacts(data.artifacts),
		Targets:      targetStatuses(s.cfg, data.entries),
		Reconcile:    plan.Counts(),
		Validation:   ValidationSummary{Issues: len(issues)},
		Capabilities: capabilities(),
		Config:       configInfo(s.cfg),
		Monitor:      s.MonitorStatus(),
	}
}

func (s *Service) buildSources(data dashboardData) []SourceStatus {
	onePassword := SourceStatus{
		ID:          "1password",
		Name:        "1Password Secure Notes",
		Type:        "1password",
		Enabled:     s.cfg.OnePassword.Enabled,
		Healthy:     data.signedIn && s.cfg.OnePassword.Enabled && data.remoteErr == nil,
		Description: "Reads skl:, cmd:, and rul: Secure Notes from the configured vault.",
	}
	if data.signedIn && s.cfg.OnePassword.Enabled {
		if data.remoteErr != nil {
			onePassword.Error = data.remoteErr.Error()
		} else {
			onePassword.Count = len(data.remote)
		}
	}

	local := SourceStatus{
		ID:          "local",
		Name:        "Local shared folder",
		Type:        "local",
		Enabled:     s.cfg.LocalSource.Enabled,
		Healthy:     s.cfg.LocalSource.Enabled,
		Count:       countArtifacts(data.artifacts).Total,
		Description: "Uses the local shared/ corpus as an offline cache and development source.",
	}

	return []SourceStatus{onePassword, local}
}

func (s *Service) GetOverview() (Overview, error) {
	arts, _ := artifacts.LoadFromDisk(s.cfg.RepoDir)
	entries, _ := install.New(s.cfg).Diff(s.cfg.Tools)
	plan := reconcile.FromInstallEntries(entries)
	issues := validate.Validate(arts)

	return Overview{
		Vault:        s.cfg.Vault,
		RepoDir:      s.cfg.RepoDir,
		OPSignedIn:   op.NewClient(s.cfg.Vault, s.cfg.Item).IsSignedIn(),
		Sources:      s.ListSources(),
		Artifact:     countArtifacts(arts),
		Targets:      targetStatuses(s.cfg, entries),
		Reconcile:    plan.Counts(),
		Validation:   ValidationSummary{Issues: len(issues)},
		Capabilities: capabilities(),
		Config:       configInfo(s.cfg),
		Monitor:      s.MonitorStatus(),
	}, nil
}

func (s *Service) ListSources() []SourceStatus {
	client := op.NewClient(s.cfg.Vault, s.cfg.Item)
	signedIn := client.IsSignedIn()
	onePassword := SourceStatus{
		ID:          "1password",
		Name:        "1Password Secure Notes",
		Type:        "1password",
		Enabled:     s.cfg.OnePassword.Enabled,
		Healthy:     signedIn && s.cfg.OnePassword.Enabled,
		Description: "Reads skl:, cmd:, and rul: Secure Notes from the configured vault.",
	}
	if signedIn && s.cfg.OnePassword.Enabled {
		items, err := client.ListSecureNotes()
		if err != nil {
			onePassword.Healthy = false
			onePassword.Error = err.Error()
		} else {
			onePassword.Count = len(items)
		}
	}

	local := SourceStatus{
		ID:          "local",
		Name:        "Local shared folder",
		Type:        "local",
		Enabled:     s.cfg.LocalSource.Enabled,
		Healthy:     s.cfg.LocalSource.Enabled,
		Count:       countArtifactsOrZero(s.cfg.RepoDir).Total,
		Description: "Uses the local shared/ corpus as an offline cache and development source.",
	}

	return []SourceStatus{onePassword, local}
}

func (s *Service) ListArtifacts() ([]ArtifactDTO, error) {
	arts, err := artifacts.LoadFromDisk(s.cfg.RepoDir)
	if err != nil {
		return nil, err
	}
	return artifactDTOs(arts, s.cfg.RepoDir), nil
}

func artifactDTOs(arts []artifacts.Artifact, repoDir string) []ArtifactDTO {
	out := make([]ArtifactDTO, 0, len(arts))
	for _, a := range arts {
		a := a
		out = append(out, ArtifactDTO{
			Name:        a.Name,
			Kind:        string(a.Kind),
			Content:     a.Content,
			ContentHash: a.ContentHash(),
			ContentMD5:  a.ContentMD5(),
			SharedPath:  filepath.Join(repoDir, a.SharedPath()),
			ClaudePath:  a.NativePath(config.ToolClaude),
			CursorPath:  a.NativePath(config.ToolCursor),
		})
	}
	return out
}

func renderedMD5ByTool(a artifacts.Artifact) map[string]string {
	out := map[string]string{}
	for _, tool := range config.AllTools {
		if artifacts.SupportedByTool(tool, a.Kind) {
			out[string(tool)] = a.RenderedMD5(tool)
		}
	}
	return out
}

func (s *Service) PreviewReconcile() (*reconcile.Plan, error) {
	entries, err := install.New(s.cfg).Diff(s.cfg.Tools)
	if err != nil {
		return nil, err
	}
	return reconcile.FromInstallEntries(entries), nil
}

func (s *Service) ApplyReconcile() (*reconcile.Plan, error) {
	entries, err := install.New(s.cfg).Install(false, false, s.cfg.Tools)
	if err != nil {
		return nil, err
	}
	return reconcile.FromInstallEntries(entries), nil
}

func (s *Service) SyncSources() (SyncResponse, error) {
	result, err := skillzsync.New(s.cfg).Sync(false, s.cfg.Tools)
	if err != nil {
		return SyncResponse{}, err
	}
	changes := make([]string, 0, len(result.Changes))
	for _, ch := range result.Changes {
		changes = append(changes, fmt.Sprintf("%s %s", ch.Status, ch.Path))
	}
	return SyncResponse{
		Changed: result.DriftCount,
		Changes: changes,
		Skipped: result.Skipped,
	}, nil
}

func (s *Service) ScanDashboard() (DashboardState, error) {
	if err := s.signIn1PasswordIfEnabled(); err != nil {
		return DashboardState{}, err
	}
	s.ScanNow("manual")
	return s.GetDashboardState()
}

func (s *Service) ApplyReconcileDashboard() (DashboardState, error) {
	if _, err := s.ApplyReconcile(); err != nil {
		return DashboardState{}, err
	}
	return s.GetDashboardState()
}

func (s *Service) ApplyReconcileToToolsDashboard(toolIDs []string) (DashboardState, error) {
	tools, err := parseToolIDs(toolIDs)
	if err != nil {
		return DashboardState{}, err
	}
	if len(tools) == 0 {
		tools = s.cfg.Tools
	}
	if _, err := install.New(s.cfg).Install(false, false, tools); err != nil {
		return DashboardState{}, err
	}
	return s.GetDashboardState()
}

func (s *Service) ApplyReconcileItemsDashboard(toolID string, itemIDs []string) (DashboardState, error) {
	tools, err := parseToolIDs([]string{toolID})
	if err != nil {
		return DashboardState{}, err
	}
	if len(tools) != 1 {
		return DashboardState{}, fmt.Errorf("one destination tool is required")
	}
	selected := map[string]bool{}
	for _, id := range itemIDs {
		selected[id] = true
	}
	if len(selected) == 0 {
		return s.GetDashboardState()
	}
	entries, err := install.New(s.cfg).Diff(tools)
	if err != nil {
		return DashboardState{}, err
	}
	arts, err := artifacts.LoadFromDisk(s.cfg.RepoDir)
	if err != nil {
		return DashboardState{}, err
	}
	byKey := map[string]artifacts.Artifact{}
	for _, a := range arts {
		byKey[fmt.Sprintf("%s/%s", a.Kind, a.Name)] = a
	}
	for _, entry := range entries {
		id := reconcileItemID(string(entry.Tool), entry.Kind, entry.Name, string(reconcileActionForStatus(entry.Status)))
		if !selected[id] {
			continue
		}
		switch entry.Status {
		case install.OnlyInRepo, install.Changed:
			artifact, ok := byKey[fmt.Sprintf("%s/%s", entry.Kind, entry.Name)]
			if !ok {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(entry.FullPath), 0o755); err != nil {
				return DashboardState{}, err
			}
			if err := os.WriteFile(entry.FullPath, []byte(artifact.Render(entry.Tool)), 0o644); err != nil {
				return DashboardState{}, fmt.Errorf("install %s: %w", entry.FullPath, err)
			}
		case install.OnlyInHome:
			if err := os.Remove(entry.FullPath); err != nil && !os.IsNotExist(err) {
				return DashboardState{}, err
			}
		}
	}
	return s.GetDashboardState()
}

func (s *Service) SyncSourcesDashboard() (DashboardState, error) {
	if _, err := s.SyncSources(); err != nil {
		return DashboardState{}, err
	}
	return s.GetDashboardState()
}

func (s *Service) SyncSourcesToToolsDashboard(toolIDs []string) (DashboardState, error) {
	tools, err := parseToolIDs(toolIDs)
	if err != nil {
		return DashboardState{}, err
	}
	if _, err := skillzsync.New(s.cfg).Sync(false, tools); err != nil {
		return DashboardState{}, err
	}
	return s.GetDashboardState()
}

func (s *Service) ApplyOnePasswordArtifactsToToolDashboard(toolID string, artifactKeys []string) (DashboardState, error) {
	tools, err := parseToolIDs([]string{toolID})
	if err != nil {
		return DashboardState{}, err
	}
	if len(tools) != 1 {
		return DashboardState{}, fmt.Errorf("one destination tool is required")
	}
	selected := map[string]bool{}
	for _, key := range artifactKeys {
		selected[key] = true
	}
	if len(selected) == 0 {
		return s.GetDashboardState()
	}
	client := op.NewClient(s.cfg.Vault, s.cfg.Item)
	if !client.IsSignedIn() {
		if err := client.SignIn(); err != nil {
			return DashboardState{}, err
		}
	}
	items, err := client.GetSecureNotes()
	if err != nil {
		return DashboardState{}, err
	}
	for _, artifact := range artifacts.FromItems(items) {
		key := fmt.Sprintf("%s/%s", artifact.Kind, artifact.Name)
		if !selected[key] || !artifacts.SupportedByTool(tools[0], artifact.Kind) {
			continue
		}
		if err := s.writeArtifactToRepoAndTool(artifact, tools[0]); err != nil {
			return DashboardState{}, err
		}
	}
	return s.GetDashboardState()
}

func (s *Service) writeArtifactToRepoAndTool(artifact artifacts.Artifact, tool config.Tool) error {
	sharedPath := filepath.Join(s.cfg.RepoDir, artifact.SharedPath())
	if err := os.MkdirAll(filepath.Dir(sharedPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(sharedPath, []byte(artifact.Content), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", sharedPath, err)
	}

	nativePath := artifact.NativePath(tool)
	if nativePath == "" {
		return nil
	}
	repoNativePath := filepath.Join(s.cfg.RepoDir, filepath.FromSlash(nativePath))
	rendered := []byte(artifact.Render(tool))
	if err := os.MkdirAll(filepath.Dir(repoNativePath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(repoNativePath, rendered, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", repoNativePath, err)
	}

	homeRel := strings.TrimPrefix(filepath.ToSlash(nativePath), "."+string(tool)+"/")
	homePath := filepath.Join(s.cfg.HomeDir(tool), filepath.FromSlash(homeRel))
	if err := os.MkdirAll(filepath.Dir(homePath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(homePath, rendered, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", homePath, err)
	}
	return nil
}

func (s *Service) SaveConfigDashboard(editable config.EditableConfig) (DashboardState, error) {
	if err := s.SaveConfig(editable); err != nil {
		return DashboardState{}, err
	}
	return s.GetDashboardState()
}

func (s *Service) SaveVaultDashboard(name string) (DashboardState, error) {
	if err := s.SaveVault(name); err != nil {
		return DashboardState{}, err
	}
	return s.GetDashboardState()
}

func (s *Service) ListLocalMachineArtifacts() ([]LocalArtifactDTO, error) {
	arts, err := s.localMachineArtifacts()
	if err != nil {
		return nil, err
	}
	return localArtifactDTOs(arts), nil
}

func localArtifactDTOs(arts []localMachineArtifact) []LocalArtifactDTO {
	out := make([]LocalArtifactDTO, 0, len(arts))
	for _, item := range arts {
		out = append(out, LocalArtifactDTO{
			Tool:        item.Tool,
			Kind:        string(item.Artifact.Kind),
			Name:        item.Artifact.Name,
			Path:        item.Path,
			FullPath:    item.FullPath,
			ContentMD5:  item.Artifact.ContentMD5(),
			ContentHash: item.Artifact.ContentHash(),
			Content:     item.Artifact.Content,
		})
	}
	return out
}

func (s *Service) PreviewPushToSource(sourceID string) ([]PushOperation, error) {
	if sourceID != "1password" {
		return nil, fmt.Errorf("source %q does not support local-to-source sync yet", sourceID)
	}
	localItems, err := s.localMachineArtifacts()
	if err != nil {
		return nil, err
	}
	remoteItems, err := op.NewClient(s.cfg.Vault, s.cfg.Item).GetSecureNotes()
	if err != nil {
		return nil, err
	}
	return buildPushPlan(sourceID, localItems, onePasswordArtifactsByTitle(remoteItems)), nil
}

func (s *Service) ApplyPushToSource(sourceID string, ids []string) (DashboardState, error) {
	if sourceID != "1password" {
		return DashboardState{}, fmt.Errorf("source %q does not support local-to-source sync yet", sourceID)
	}
	selected := map[string]bool{}
	for _, id := range ids {
		selected[id] = true
	}
	ops, err := s.PreviewPushToSource(sourceID)
	if err != nil {
		return DashboardState{}, err
	}
	client := op.NewClient(s.cfg.Vault, s.cfg.Item)
	for _, operation := range ops {
		if !selected[operation.ID] {
			continue
		}
		if operation.Action != PushCreate && operation.Action != PushUpdate {
			continue
		}
		if err := client.UpsertSecureNote(operation.Title, operation.Content); err != nil {
			return DashboardState{}, err
		}
	}
	return s.GetDashboardState()
}

func (s *Service) ValidateCorpus() ([]validate.Issue, error) {
	arts, err := artifacts.LoadFromDisk(s.cfg.RepoDir)
	if err != nil {
		return nil, err
	}
	return validate.Validate(arts), nil
}

func (s *Service) RunDoctor() (*doctor.Report, error) {
	return doctor.Run(s.cfg)
}

func (s *Service) SignIn1Password() error {
	return op.NewClient(s.cfg.Vault, s.cfg.Item).SignIn()
}

func (s *Service) signIn1PasswordIfEnabled() error {
	if !s.cfg.OnePassword.Enabled {
		return nil
	}
	return s.SignIn1Password()
}

func (s *Service) ListVaults() ([]VaultOption, error) {
	client := op.NewClient(s.cfg.Vault, s.cfg.Item)
	if !client.IsSignedIn() {
		if err := client.SignIn(); err != nil {
			return nil, err
		}
	}
	vaults, err := client.ListVaults()
	if err != nil {
		return nil, err
	}
	out := make([]VaultOption, 0, len(vaults))
	for _, v := range vaults {
		out = append(out, VaultOption{ID: v.ID, Name: v.Name})
	}
	return out, nil
}

func (s *Service) SaveVault(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("vault name is required")
	}
	if err := config.SaveOnePasswordVault(s.cfg.ConfigPath, name); err != nil {
		return err
	}
	s.reloadConfig()
	return nil
}

func (s *Service) SaveConfig(editable config.EditableConfig) error {
	if err := config.SaveEditable(s.cfg.ConfigPath, editable); err != nil {
		return err
	}
	s.reloadConfig()
	return nil
}

func (s *Service) SearchItems() ([]SearchItem, error) {
	data, err := s.loadDashboardData()
	if err != nil {
		return nil, err
	}
	return s.buildSearchItems(data), nil
}

func (s *Service) buildSearchItems(data dashboardData) []SearchItem {
	items := make([]SearchItem, 0, len(data.artifacts)+len(data.entries)+len(data.remote))
	if s.cfg.OnePassword.Enabled && data.signedIn {
		if data.remoteErr != nil {
			items = append(items, SearchItem{
				Name:   "Unable to list Secure Notes",
				Kind:   "error",
				Source: "1password",
				Path:   data.remoteErr.Error(),
				State:  "error",
			})
		} else {
			for i := range data.remote {
				note := data.remote[i]
				if a, ok := artifacts.FromItem(&note); ok {
					items = append(items, SearchItem{
						Name:        a.Name,
						Kind:        string(a.Kind),
						Source:      "1password",
						Path:        note.Title,
						State:       "available",
						ContentMD5:  a.ContentMD5(),
						ContentHash: a.ContentHash(),
						RenderedMD5: renderedMD5ByTool(a),
					})
					continue
				}
				content := note.NoteContent()
				items = append(items, SearchItem{
					Name:       note.Title,
					Kind:       "note",
					Source:     "1password",
					Path:       note.Title,
					State:      "ignored",
					ContentMD5: artifacts.MD5String(content),
				})
			}
		}
	}
	for _, a := range data.artifacts {
		items = append(items, SearchItem{
			Name:        a.Name,
			Kind:        string(a.Kind),
			Source:      "local",
			Path:        a.SharedPath(),
			FullPath:    filepath.Join(s.cfg.RepoDir, a.SharedPath()),
			State:       "source",
			ContentMD5:  a.ContentMD5(),
			ContentHash: a.ContentHash(),
			RenderedMD5: renderedMD5ByTool(a),
		})
	}
	for _, e := range data.entries {
		items = append(items, SearchItem{
			Name:         e.Name,
			Kind:         e.Kind,
			Tool:         string(e.Tool),
			Target:       string(e.Tool),
			Path:         e.Path,
			FullPath:     e.FullPath,
			State:        string(e.Status),
			ContentMD5:   e.ExpectedMD5,
			ContentHash:  e.ExpectedHash,
			InstalledMD5: e.InstalledMD5,
		})
	}
	return items
}

func (s *Service) StartMonitoring() {
	s.StopMonitoring()
	s.cancelScan = make(chan struct{})
	s.ScanNow("startup")
	if !s.cfg.Monitoring.Enabled {
		return
	}
	go s.monitorLoop(s.cancelScan)
	if s.cfg.Monitoring.WatchFileSystem {
		go s.watchLoop(s.cancelScan)
	}
}

func (s *Service) StopMonitoring() {
	if s.cancelScan != nil {
		close(s.cancelScan)
		s.cancelScan = nil
	}
}

func (s *Service) ScanNow(trigger string) MonitorStatus {
	entries, _ := install.New(s.cfg).Diff(s.cfg.Tools)
	drift := 0
	for _, e := range entries {
		if e.Status != install.InSync {
			drift++
		}
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.monitor.Enabled = s.cfg.Monitoring.Enabled
	s.monitor.Interval = s.cfg.MonitoringIntervalString()
	s.monitor.LastScan = now.Format(time.RFC3339)
	s.monitor.LastTrigger = trigger
	s.monitor.DriftCount = drift
	if s.cfg.Monitoring.Enabled && s.cfg.Monitoring.Interval > 0 {
		s.monitor.NextScan = now.Add(s.cfg.Monitoring.Interval).Format(time.RFC3339)
	}
	return s.monitor
}

func (s *Service) MonitorStatus() MonitorStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.monitor
}

func (s *Service) monitorLoop(done <-chan struct{}) {
	interval := s.cfg.Monitoring.Interval
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.ScanNow("schedule")
		case <-done:
			return
		}
	}
}

func (s *Service) watchLoop(done <-chan struct{}) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return
	}
	defer watcher.Close()
	for _, path := range s.watchPaths() {
		_ = watcher.Add(path)
	}
	s.mu.Lock()
	s.monitor.Watching = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.monitor.Watching = false
		s.mu.Unlock()
	}()

	var debounce *time.Timer
	for {
		select {
		case <-watcher.Events:
			if debounce != nil {
				debounce.Stop()
			}
			debounce = time.AfterFunc(750*time.Millisecond, func() {
				s.ScanNow("filesystem")
			})
		case <-watcher.Errors:
		case <-done:
			return
		}
	}
}

func (s *Service) watchPaths() []string {
	paths := []string{s.cfg.RepoDir}
	for _, tool := range s.cfg.Tools {
		path := s.cfg.HomeDir(tool)
		if _, err := os.Stat(path); err == nil {
			paths = append(paths, path)
		}
	}
	return paths
}

func (s *Service) reloadConfig() {
	s.StopMonitoring()
	s.cfg = config.Load()
	s.StartMonitoring()
}

type localMachineArtifact struct {
	Tool     string
	Path     string
	FullPath string
	Artifact artifacts.Artifact
}

func (s *Service) localMachineArtifacts() ([]localMachineArtifact, error) {
	var out []localMachineArtifact
	for _, tool := range s.cfg.Tools {
		home := s.cfg.HomeDir(tool)
		items, err := readToolArtifacts(tool, home)
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		out = append(out, items...)
	}
	return out, nil
}

func readToolArtifacts(tool config.Tool, home string) ([]localMachineArtifact, error) {
	switch tool {
	case config.ToolClaude:
		return readClaudeArtifacts(home)
	case config.ToolCursor:
		return readCursorArtifacts(home)
	default:
		return nil, nil
	}
}

func readClaudeArtifacts(home string) ([]localMachineArtifact, error) {
	var out []localMachineArtifact
	for _, spec := range []struct {
		dir  string
		kind artifacts.Kind
	}{
		{dir: "skills", kind: artifacts.KindSkill},
		{dir: "commands", kind: artifacts.KindCommand},
	} {
		items, err := readFlatMarkdownArtifacts(config.ToolClaude, home, spec.dir, spec.kind, ".md")
		if err != nil {
			return nil, err
		}
		out = append(out, items...)
	}
	return out, nil
}

func readCursorArtifacts(home string) ([]localMachineArtifact, error) {
	var out []localMachineArtifact
	for _, spec := range []struct {
		dir  string
		kind artifacts.Kind
		ext  string
	}{
		{dir: "commands", kind: artifacts.KindCommand, ext: ".md"},
		{dir: "rules", kind: artifacts.KindRule, ext: ".mdc"},
	} {
		items, err := readFlatMarkdownArtifacts(config.ToolCursor, home, spec.dir, spec.kind, spec.ext)
		if err != nil {
			return nil, err
		}
		out = append(out, items...)
	}
	skillsDir := filepath.Join(home, "skills")
	entries, err := os.ReadDir(skillsDir)
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		rel := filepath.Join("skills", entry.Name(), "SKILL.md")
		content, err := os.ReadFile(filepath.Join(home, rel))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, localMachineArtifact{
			Tool:     string(config.ToolCursor),
			Path:     rel,
			FullPath: filepath.Join(home, rel),
			Artifact: artifacts.Artifact{
				Name:    entry.Name(),
				Kind:    artifacts.KindSkill,
				Content: stripFrontmatter(string(content)),
			},
		})
	}
	return out, nil
}

func readFlatMarkdownArtifacts(tool config.Tool, home, dir string, kind artifacts.Kind, ext string) ([]localMachineArtifact, error) {
	root := filepath.Join(home, dir)
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []localMachineArtifact
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ext) {
			continue
		}
		rel := filepath.Join(dir, entry.Name())
		content, err := os.ReadFile(filepath.Join(home, rel))
		if err != nil {
			return nil, err
		}
		out = append(out, localMachineArtifact{
			Tool:     string(tool),
			Path:     rel,
			FullPath: filepath.Join(home, rel),
			Artifact: artifacts.Artifact{
				Name:    strings.TrimSuffix(entry.Name(), ext),
				Kind:    kind,
				Content: stripFrontmatter(string(content)),
			},
		})
	}
	return out, nil
}

func stripFrontmatter(content string) string {
	content = strings.TrimPrefix(content, "\ufeff")
	if !strings.HasPrefix(content, "---\n") {
		return content
	}
	rest := strings.TrimPrefix(content, "---\n")
	parts := strings.SplitN(rest, "\n---\n", 2)
	if len(parts) != 2 {
		return content
	}
	return parts[1]
}

func onePasswordArtifactsByTitle(items []op.Item) map[string]artifacts.Artifact {
	out := map[string]artifacts.Artifact{}
	for i := range items {
		if a, ok := artifacts.FromItem(&items[i]); ok {
			out[artifactTitle(a.Kind, a.Name)] = a
		}
	}
	return out
}

func buildPushPlan(sourceID string, localItems []localMachineArtifact, remote map[string]artifacts.Artifact) []PushOperation {
	type grouped struct {
		items []localMachineArtifact
	}
	groups := map[string]grouped{}
	for _, item := range localItems {
		key := fmt.Sprintf("%s/%s", item.Artifact.Kind, item.Artifact.Name)
		group := groups[key]
		group.items = append(group.items, item)
		groups[key] = group
	}

	var out []PushOperation
	for _, group := range groups {
		if len(group.items) == 0 {
			continue
		}
		first := group.items[0]
		conflict := false
		for _, item := range group.items[1:] {
			if item.Artifact.ContentMD5() != first.Artifact.ContentMD5() {
				conflict = true
				break
			}
		}
		if conflict {
			for _, item := range group.items {
				title := artifactTitle(item.Artifact.Kind, item.Artifact.Name)
				out = append(out, pushOperation(sourceID, item, remote[title], PushConflict, title, "choose one local version"))
			}
			continue
		}
		title := artifactTitle(first.Artifact.Kind, first.Artifact.Name)
		remoteArtifact, exists := remote[title]
		action := PushCreate
		if exists {
			action = PushUpdate
			if remoteArtifact.ContentMD5() == first.Artifact.ContentMD5() {
				action = PushSkip
			}
		}
		out = append(out, pushOperation(sourceID, first, remoteArtifact, action, title, ""))
	}
	return out
}

func pushOperation(sourceID string, item localMachineArtifact, remote artifacts.Artifact, action PushAction, title, message string) PushOperation {
	localMD5 := item.Artifact.ContentMD5()
	sourceMD5 := ""
	if remote.Name != "" {
		sourceMD5 = remote.ContentMD5()
	}
	id := fmt.Sprintf("%s/%s/%s/%s", item.Tool, item.Artifact.Kind, item.Artifact.Name, action)
	return PushOperation{
		ID:        id,
		SourceID:  sourceID,
		Tool:      item.Tool,
		Kind:      string(item.Artifact.Kind),
		Name:      item.Artifact.Name,
		Title:     title,
		Path:      item.Path,
		FullPath:  item.FullPath,
		Action:    action,
		State:     string(action),
		SourceMD5: sourceMD5,
		LocalMD5:  localMD5,
		Content:   item.Artifact.Content,
		Message:   message,
	}
}

func parseToolIDs(toolIDs []string) ([]config.Tool, error) {
	var tools []config.Tool
	for _, id := range toolIDs {
		id = strings.TrimSpace(strings.ToLower(id))
		if id == "" || id == "local" || id == "1password" {
			continue
		}
		tool := config.Tool(id)
		if tool != config.ToolClaude && tool != config.ToolCursor {
			return nil, fmt.Errorf("unknown tool %q", id)
		}
		tools = append(tools, tool)
	}
	return tools, nil
}

func reconcileActionForStatus(status install.DriftStatus) reconcile.Action {
	switch status {
	case install.OnlyInRepo:
		return reconcile.ActionAdd
	case install.Changed:
		return reconcile.ActionUpdate
	case install.OnlyInHome:
		return reconcile.ActionRemove
	default:
		return reconcile.ActionNone
	}
}

func reconcileItemID(tool, kind, name, action string) string {
	return fmt.Sprintf("plan:%s:%s:%s:%s", tool, kind, name, action)
}

func artifactTitle(kind artifacts.Kind, name string) string {
	switch kind {
	case artifacts.KindSkill:
		return "skl:" + name
	case artifacts.KindCommand:
		return "cmd:" + name
	case artifacts.KindRule:
		return "rul:" + name
	default:
		return string(kind) + ":" + name
	}
}

func countArtifactsOrZero(repoDir string) ArtifactCounts {
	arts, err := artifacts.LoadFromDisk(repoDir)
	if err != nil {
		return ArtifactCounts{}
	}
	return countArtifacts(arts)
}

func countArtifacts(arts []artifacts.Artifact) ArtifactCounts {
	counts := ArtifactCounts{Total: len(arts)}
	for _, a := range arts {
		switch a.Kind {
		case artifacts.KindSkill:
			counts.Skills++
		case artifacts.KindCommand:
			counts.Commands++
		case artifacts.KindRule:
			counts.Rules++
		}
	}
	return counts
}

func targetStatuses(cfg *config.Config, entries []install.Entry) []TargetStatus {
	byTool := map[config.Tool]*TargetStatus{}
	for _, tool := range cfg.Tools {
		byTool[tool] = &TargetStatus{
			ID:      string(tool),
			Name:    string(tool),
			Enabled: true,
			HomeDir: cfg.HomeDir(tool),
			Healthy: true,
		}
		_, statErr := os.Stat(byTool[tool].HomeDir)
		byTool[tool].Exists = statErr == nil
		byTool[tool].Healthy = statErr == nil
	}
	for _, entry := range entries {
		target := byTool[entry.Tool]
		if target == nil {
			continue
		}
		switch entry.Status {
		case install.InSync:
			target.InSync++
		case install.OnlyInRepo:
			target.Missing++
		case install.Changed:
			target.Changed++
		case install.OnlyInHome:
			target.Extra++
		}
	}
	out := make([]TargetStatus, 0, len(byTool))
	for _, tool := range cfg.Tools {
		out = append(out, *byTool[tool])
	}
	return out
}

func capabilities() []Capability {
	return []Capability{
		{ID: "agent-sync", Title: "Agent Sync", Description: "Smart rsync for skills, commands, and rules across sources and local tools.", Enabled: true},
		{ID: "mcp-servers", Title: "MCP Servers", Description: "Configure, start, stop, and inspect MCP servers.", Enabled: false},
		{ID: "agent-gateway", Title: "Agent Gateway", Description: "Launch, monitor, and control local or cloud agents.", Enabled: false},
		{ID: "dev-tools", Title: "Dev Tools", Description: "Bundle repo-specific commands, health checks, and logs.", Enabled: false},
	}
}

func configInfo(cfg *config.Config) ConfigInfo {
	tools := make([]ToolConfig, 0, len(config.AllTools))
	for _, tool := range config.AllTools {
		homeDir := cfg.HomeDir(tool)
		_, err := os.Stat(homeDir)
		tools = append(tools, ToolConfig{
			ID:      string(tool),
			Enabled: cfg.ToolEnabled(tool),
			HomeDir: homeDir,
			Exists:  err == nil,
		})
	}
	return ConfigInfo{
		Path:                   cfg.ConfigPath,
		Loaded:                 cfg.ConfigLoaded,
		LocalDir:               cfg.LocalDir,
		Tools:                  tools,
		Editable:               cfg.Editable(),
		MonitoringEnabled:      cfg.Monitoring.Enabled,
		MonitoringInterval:     cfg.MonitoringIntervalString(),
		MonitoringWatchEnabled: cfg.Monitoring.WatchFileSystem,
	}
}
