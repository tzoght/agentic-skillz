import React, { useEffect, useMemo, useState } from 'react'
import { createRoot } from 'react-dom/client'
import './styles.css'

const api = () => window.go?.main?.App

const fallbackOverview = {
  vault: 'agentic-skillz',
  repoDir: 'local workspace',
  opSignedIn: false,
  sources: [
    { id: '1password', name: '1Password Secure Notes', type: '1password', enabled: true, healthy: false, count: 0, description: 'Reads skl:, cmd:, and rul: notes.' },
    { id: 'local', name: 'Local shared folder', type: 'local', enabled: true, healthy: true, count: 0, description: 'Uses shared/ as an offline cache.' }
  ],
  artifact: { skills: 0, commands: 0, rules: 0, total: 0 },
  targets: [],
  reconcile: {},
  validation: { issues: 0 },
  capabilities: [
    { id: 'agent-sync', title: 'Agent Sync', description: 'Smart rsync for skills, commands, and rules across sources and local tools.', enabled: true },
    { id: 'mcp-servers', title: 'MCP Servers', description: 'Configure, start, stop, and inspect MCP servers.', enabled: false },
    { id: 'agent-gateway', title: 'Agent Gateway', description: 'Launch, monitor, and control local or cloud agents.', enabled: false },
    { id: 'dev-tools', title: 'Dev Tools', description: 'Bundle repo-specific commands, health checks, and logs.', enabled: false }
  ]
}

const toolIDs = ['claude', 'cursor']
const directionOptions = [
  { id: 'source-to-destination', label: 'Source -> Destination' },
  { id: 'destination-to-source', label: 'Destination -> Source' },
  { id: 'skip', label: 'Skip' },
]

const syncFilters = [
  { id: 'all', label: 'All' },
  { id: 'actionable', label: 'Needs action' },
  { id: 'add', label: 'Add' },
  { id: 'update', label: 'Update' },
  { id: 'remove', label: 'Remove' },
  { id: 'none', label: 'In sync' },
]

function App() {
  const [screen, setScreen] = useState('home')
  const [tab, setTab] = useState('sync')
  const [overview, setOverview] = useState(fallbackOverview)
  const [artifacts, setArtifacts] = useState([])
  const [plan, setPlan] = useState({ operations: [] })
  const [pushPlan, setPushPlan] = useState([])
  const [localItems, setLocalItems] = useState([])
  const [searchItems, setSearchItems] = useState([])
  const [issues, setIssues] = useState([])
  const [doctor, setDoctor] = useState(null)
  const [busy, setBusy] = useState(false)
  const [vaults, setVaults] = useState([])
  const [vaultQuery, setVaultQuery] = useState('')
  const [configDraft, setConfigDraft] = useState(null)
  const [autoSignInAttempted, setAutoSignInAttempted] = useState(false)
  const [sourceId, setSourceId] = useState('1password')
  const [destinationId, setDestinationId] = useState('cursor')
  const [rowDirections, setRowDirections] = useState({})
  const [selectedRowIds, setSelectedRowIds] = useState([])
  const [syncFilter, setSyncFilter] = useState('all')
  const [progressModal, setProgressModal] = useState(null)

  function applyDashboardState(state) {
    if (!state) return
    const nextOverview = state.overview || fallbackOverview
    setOverview(nextOverview)
    setArtifacts(state.artifacts || [])
    setPlan(state.plan || { operations: [] })
    setSearchItems(state.search || [])
    setPushPlan(state.pushPlan || [])
    setLocalItems(state.localItems || [])
    setConfigDraft(nextOverview.config?.editable || null)
  }

  async function runWithProgress(title, stage, fn, options = {}) {
    setBusy(true)
    setProgressModal({ title, stage, done: options.startDone || 16, error: '', eyebrow: options.eyebrow || 'Progress' })
    try {
      const result = await fn(next => setProgressModal(current => current && { ...current, ...next }))
      setProgressModal(current => current && { ...current, stage: options.doneStage || 'Complete', done: 100 })
      window.setTimeout(() => setProgressModal(null), options.holdMs || 650)
      return result
    } catch (error) {
      setProgressModal(current => current && {
        ...current,
        stage: 'Failed',
        done: 100,
        error: String(error),
        failureTitle: options.failureTitle || `${title} failed`,
      })
      throw error
    } finally {
      setBusy(false)
    }
  }

  async function refresh() {
    const backend = api()
    if (!backend) return
    applyDashboardState(await backend.GetDashboardState())
  }

  useEffect(() => {
    refresh()
  }, [])

  useEffect(() => {
    const enabled = overview.config?.editable?.onePasswordEnabled ?? true
    if (!api() || !enabled || overview.opSignedIn || autoSignInAttempted) return
    setAutoSignInAttempted(true)
    signIn1Password()
  }, [overview.opSignedIn, overview.config?.editable?.onePasswordEnabled, autoSignInAttempted])

  async function signIn1Password() {
    await runWithProgress('Signing in to 1Password', 'Opening 1Password CLI session', async update => {
      update({ stage: 'Waiting for authentication', done: 45 })
      await api().SignIn1Password()
      update({ stage: 'Refreshing vault state', done: 76 })
      applyDashboardState(await api().GetDashboardState())
    }, { eyebrow: '1Password', failureTitle: 'Sign-in failed' }).catch(() => {})
  }

  async function refreshComparison() {
    await runWithProgress('Refreshing comparison', `Comparing ${endpointName(sourceId, overview)} to ${endpointName(destinationId, overview)}`, async update => {
      update({ stage: 'Signing in and reading sources', done: 28 })
      const state = await api().ScanDashboard()
      update({ stage: 'Building sync plan', done: 78 })
      applyDashboardState(state)
    }, { eyebrow: 'Refresh', failureTitle: 'Refresh failed' }).catch(() => {})
  }

  async function syncSelection({ rows, directionById, selectedIds }) {
    const selectedRows = rows.filter(row => selectedIds.includes(row.id) && directionById[row.id] !== 'skip')
    if (selectedRows.length === 0) return

    await runWithProgress('Syncing selected items', `Preparing ${selectedRows.length} item${selectedRows.length === 1 ? '' : 's'}`, async update => {
      let latestState = null
      const sourceToDest = selectedRows.filter(row => directionById[row.id] === 'source-to-destination')
      const destToSource = selectedRows.filter(row => directionById[row.id] === 'destination-to-source')

      update({ stage: 'Applying source to destination changes', done: 38 })
      latestState = await applyDirectionalRows(sourceId, destinationId, sourceToDest, true)

      if (destToSource.length > 0) {
        update({ stage: 'Applying destination back to source changes', done: 68 })
        latestState = await applyDirectionalRows(sourceId, destinationId, destToSource, false)
      }

      update({ stage: 'Refreshing dashboard state', done: 88 })
      applyDashboardState(latestState || await api().GetDashboardState())
      setSelectedRowIds([])
    }, { eyebrow: 'Sync', failureTitle: 'Sync failed' }).catch(() => {})
  }

  async function applyDirectionalRows(source, destination, rows, sourceToDestination) {
    if (rows.length === 0) return null
    const from = sourceToDestination ? source : destination
    const to = sourceToDestination ? destination : source

    if (to === '1password') {
      const pushIDs = rows.map(row => row.pushId).filter(Boolean)
      if (pushIDs.length > 0) return api().ApplyPushToSource('1password', pushIDs)
      return api().GetDashboardState()
    }

    if (toolIDs.includes(to)) {
      if (from === '1password') return api().ApplyOnePasswordArtifactsToToolDashboard(to, rows.map(row => `${row.kind}/${row.name}`))
      const planIDs = rows.map(row => row.planId).filter(Boolean)
      if (planIDs.length > 0) return api().ApplyReconcileItemsDashboard(to, planIDs)
      return api().ApplyReconcileToToolsDashboard([to])
    }

    if (to === 'local' && from === '1password') {
      return api().SyncSourcesToToolsDashboard([])
    }

    return api().GetDashboardState()
  }

  async function validateCorpus() {
    await runWithProgress('Validating corpus', 'Checking markdown and artifact metadata', async update => {
      const nextIssues = await api().ValidateCorpus()
      update({ stage: 'Loading validation results', done: 82 })
      setIssues(nextIssues || [])
    }, { eyebrow: 'Validate', failureTitle: 'Validation failed' }).catch(() => {})
  }

  async function runDoctor() {
    await runWithProgress('Running doctor', 'Inspecting local dependencies and auth', async update => {
      const report = await api().RunDoctor()
      update({ stage: 'Loading doctor report', done: 84 })
      setDoctor(report)
    }, { eyebrow: 'Doctor', failureTitle: 'Doctor failed' }).catch(() => {})
  }

  async function loadVaults() {
    await runWithProgress('Loading vaults', 'Signing in and listing vaults', async update => {
      const nextVaults = await api().ListVaults()
      update({ stage: 'Rendering vault choices', done: 82 })
      setVaults(nextVaults || [])
    }, { eyebrow: '1Password', failureTitle: 'Load vaults failed' }).catch(() => {})
  }

  async function saveVault(name) {
    await runWithProgress('Saving vault', `Saving ${name}`, async update => {
      applyDashboardState(await api().SaveVaultDashboard(name))
      update({ stage: 'Vault saved', done: 86 })
    }, { eyebrow: 'Settings', failureTitle: 'Save vault failed' }).catch(() => {})
  }

  async function saveConfig() {
    if (!configDraft) return
    await runWithProgress('Saving config', 'Writing local configuration', async update => {
      applyDashboardState(await api().SaveConfigDashboard(configDraft))
      update({ stage: 'Configuration saved', done: 86 })
    }, { eyebrow: 'Settings', failureTitle: 'Save config failed' }).catch(() => {})
  }

  async function browseLocalDir() {
    if (!configDraft) return
    await runWithProgress('Choosing local directory', 'Opening directory picker', async update => {
      const selectedDir = await api().SelectLocalDir(configDraft.localDir || overview.config?.localDir || '')
      update({ stage: 'Updating draft config', done: 82 })
      if (selectedDir) setConfigDraft({ ...configDraft, localDir: selectedDir })
    }, { eyebrow: 'Settings', failureTitle: 'Choose local dir failed' }).catch(() => {})
  }

  if (screen === 'home') {
    return <Home overview={overview} onOpen={() => setScreen('agent-sync')} />
  }

  return (
    <div className="app-shell compact-shell">
      <aside className="sidebar">
        <button className="back-button" onClick={() => setScreen('home')}>← All tools</button>
        <h1>Agent Sync</h1>
        <p>Pick one source, one destination, then sync only what you choose.</p>
        {['sync', 'configure'].map(item => (
          <button key={item} className={tab === item ? 'nav active' : 'nav'} onClick={() => setTab(item)}>
            {label(item)}
          </button>
        ))}
      </aside>

      <main className="workspace">
        <header className="topbar">
          <div>
            <span className="eyebrow">vault</span>
            <strong>{overview.vault}</strong>
          </div>
          <div className="topbar-actions">
            <button className="secondary-button" disabled={busy} onClick={validateCorpus}>Validate</button>
            <button className="secondary-button" disabled={busy} onClick={runDoctor}>Doctor</button>
            <div className={overview.opSignedIn ? 'pill good' : 'pill warn'}>1Password {overview.opSignedIn ? 'signed in' : 'not signed in'}</div>
          </div>
        </header>

        {progressModal && <ProgressModal progress={progressModal} eyebrow={progressModal.eyebrow || 'Progress'} onClose={() => setProgressModal(null)} />}

        {tab === 'sync' && (
          <SyncFlow
            overview={overview}
            artifacts={artifacts}
            searchItems={searchItems}
            plan={plan}
            pushPlan={pushPlan}
            localItems={localItems}
            sourceId={sourceId}
            setSourceId={setSourceId}
            destinationId={destinationId}
            setDestinationId={setDestinationId}
            rowDirections={rowDirections}
            setRowDirections={setRowDirections}
            selectedRowIds={selectedRowIds}
            setSelectedRowIds={setSelectedRowIds}
            syncFilter={syncFilter}
            setSyncFilter={setSyncFilter}
            onRefresh={refreshComparison}
            onSync={syncSelection}
            onConfigure={() => setTab('configure')}
            busy={busy}
          />
        )}
        {tab === 'configure' && <Settings overview={overview} vaults={vaults} vaultQuery={vaultQuery} setVaultQuery={setVaultQuery} onLoadVaults={loadVaults} onSaveVault={saveVault} onSignIn={signIn1Password} configDraft={configDraft} setConfigDraft={setConfigDraft} onSaveConfig={saveConfig} onBrowseLocalDir={browseLocalDir} busy={busy} />}

        <UtilityPanel issues={issues} doctor={doctor} />
      </main>
    </div>
  )
}

function Home({ overview, onOpen }) {
  const capabilities = overview.capabilities || fallbackOverview.capabilities
  return (
    <main className="home">
      <section className="hero">
        <p className="eyebrow">Agent Sync</p>
        <h1>Developer control center</h1>
        <p>Bundle artifact sync, MCP servers, agent gateways, and local dev tooling into one Mac app.</p>
      </section>
      <section className="cards">
        {capabilities.map(cap => (
          <button key={cap.id} className={cap.enabled ? 'tool-card' : 'tool-card disabled'} onClick={cap.enabled ? onOpen : undefined}>
            <span>{cap.enabled ? 'Available' : 'Coming soon'}</span>
            <h2>{cap.title}</h2>
            <p>{cap.description}</p>
          </button>
        ))}
      </section>
    </main>
  )
}

function SyncFlow({ overview, artifacts, searchItems, plan, pushPlan, localItems, sourceId, setSourceId, destinationId, setDestinationId, rowDirections, setRowDirections, selectedRowIds, setSelectedRowIds, syncFilter, setSyncFilter, onRefresh, onSync, onConfigure, busy }) {
  const endpoints = useMemo(() => buildEndpoints(overview, localItems), [overview, localItems])
  const rows = useMemo(() => buildSyncRows({ sourceId, destinationId, artifacts, searchItems, plan, pushPlan, localItems }), [sourceId, destinationId, artifacts, searchItems, plan, pushPlan, localItems])
  const visibleRows = useMemo(() => filterSyncRows(rows, syncFilter), [rows, syncFilter])
  const source = endpoints.find(endpoint => endpoint.id === sourceId) || endpoints[0]
  const destination = endpoints.find(endpoint => endpoint.id === destinationId) || endpoints[1]
  const selectedRows = rows.filter(row => selectedRowIds.includes(row.id))

  useEffect(() => {
    if (sourceId === destinationId) {
      const nextDestination = endpoints.find(endpoint => endpoint.id !== sourceId)?.id
      if (nextDestination) setDestinationId(nextDestination)
    }
  }, [sourceId, destinationId, endpoints, setDestinationId])

  useEffect(() => {
    const defaults = {}
    const selectable = []
    for (const row of rows) {
      defaults[row.id] = defaultDirection(row, sourceId, destinationId)
      if (defaults[row.id] !== 'skip') selectable.push(row.id)
    }
    setRowDirections(defaults)
    setSelectedRowIds(selectable)
  }, [rows, sourceId, destinationId, setRowDirections, setSelectedRowIds])

  return (
    <section className="simple-sync">
      <header className="simple-hero">
        <div>
          <p className="eyebrow">Source {'->'} Destination</p>
          <h2>Choose one path, then sync selected items.</h2>
          <p>Refresh compares the selected endpoints. Sync applies the row directions you choose.</p>
        </div>
        <div className="toolbar">
          <button disabled={busy} onClick={onRefresh}>Refresh comparison</button>
          <button className="secondary-button" onClick={onConfigure}>Settings</button>
        </div>
      </header>

      <div className="endpoint-layout">
        <EndpointPicker title="1. Source" endpoints={endpoints} selectedId={sourceId} onSelect={setSourceId} disabledId={destinationId} />
        <div className="route-card">
          <span className="eyebrow">Current route</span>
          <strong>{source?.name} {'->'} {destination?.name}</strong>
          <p>{routeDescription(sourceId, destinationId)}</p>
          <div className="mini-counts">
            <span>{rows.length} compared</span>
            <span>{selectedRows.length} selected</span>
            <span>{rows.filter(row => row.action !== 'none' && row.action !== 'skip').length} actionable</span>
          </div>
        </div>
        <EndpointPicker title="2. Destination" endpoints={endpoints} selectedId={destinationId} onSelect={setDestinationId} disabledId={sourceId} />
      </div>

      <section className="sync-plan-panel">
        <header className="plan-head">
          <div>
            <span className="eyebrow">Sync plan</span>
            <h3>Filter rows</h3>
          </div>
          <div className="filter-actions">
            {syncFilters.map(filter => (
              <button key={filter.id} className={syncFilter === filter.id ? 'secondary-button active' : 'secondary-button'} onClick={() => setSyncFilter(filter.id)}>{filter.label}</button>
            ))}
            <button className="apply-button" disabled={busy || selectedRows.length === 0} onClick={() => onSync({ rows, directionById: rowDirections, selectedIds: selectedRowIds })}>Apply selected ({selectedRows.length})</button>
          </div>
        </header>

        <SyncRowsTable
          allRows={rows}
          rows={visibleRows}
          sourceId={sourceId}
          destinationId={destinationId}
          selectedRowIds={selectedRowIds}
          setSelectedRowIds={setSelectedRowIds}
          rowDirections={rowDirections}
          setRowDirections={setRowDirections}
        />
      </section>
    </section>
  )
}

function EndpointPicker({ title, endpoints, selectedId, onSelect, disabledId }) {
  return (
    <section className="endpoint-picker">
      <h3>{title}</h3>
      <div className="endpoint-list">
        {endpoints.map(endpoint => {
          const disabled = endpoint.id === disabledId || !endpoint.enabled
          return (
            <button key={endpoint.id} disabled={disabled} className={selectedId === endpoint.id ? 'endpoint-card active' : 'endpoint-card'} onClick={() => onSelect(endpoint.id)}>
              <div className="card-head">
                <strong>{selectedId === endpoint.id && <span className="selected-check">✓</span>}{endpoint.name}</strong>
                <span className={endpoint.healthy ? 'dot good' : 'dot warn'}>{endpoint.healthy ? 'ready' : 'attention'}</span>
              </div>
              <p>{endpoint.description}</p>
              <div className="card-meta"><span>{endpoint.count} items</span><span>{endpoint.kind}</span></div>
            </button>
          )
        })}
      </div>
    </section>
  )
}

function SyncRowsTable({ allRows, rows, sourceId, destinationId, selectedRowIds, setSelectedRowIds, rowDirections, setRowDirections }) {
  if (rows.length === 0) {
    return <div className="empty-plan"><strong>No supported comparison for this route yet.</strong><p>Try 1Password {'->'} Cursor, 1Password {'->'} Claude, Claude {'->'} 1Password, Cursor {'->'} 1Password, or Local shared folder {'->'} a local tool.</p></div>
  }
  const selectableIds = allRows
    .filter(row => (rowDirections[row.id] || defaultDirection(row, sourceId, destinationId)) !== 'skip')
    .map(row => row.id)
  const allSelected = selectableIds.length > 0 && selectableIds.every(id => selectedRowIds.includes(id))
  return (
    <div className="table-wrap sync-table-wrap">
      <table className="compact-table sync-table">
        <thead>
          <tr>
            <th>
              <input
                type="checkbox"
                aria-label={allSelected ? 'Unselect all rows' : 'Select all rows'}
                checked={allSelected}
                disabled={selectableIds.length === 0}
                onChange={event => {
                  if (event.target.checked) setSelectedRowIds([...new Set(selectableIds)])
                  else setSelectedRowIds([])
                }}
              />
            </th>
            <th>Item</th>
            <th>Source</th>
            <th>Destination</th>
          </tr>
        </thead>
        <tbody>
          {rows.map(row => {
            const selected = selectedRowIds.includes(row.id)
            const direction = rowDirections[row.id] || defaultDirection(row, sourceId, destinationId)
            return (
              <tr key={row.id}>
                <td>
                  <input
                    type="checkbox"
                    checked={selected}
                    onChange={event => {
                      if (event.target.checked) setSelectedRowIds([...selectedRowIds, row.id])
                      else setSelectedRowIds(selectedRowIds.filter(id => id !== row.id))
                    }}
                  />
                </td>
                <td>
                  <strong>{row.kind}/{row.name}</strong>
                  <div className="row-actions-inline">
                    <span>Suggested {statePill(row.action)}</span>
                    <label>
                      Direction
                      <select
                        value={direction}
                        onChange={event => setRowDirections({ ...rowDirections, [row.id]: event.target.value })}
                      >
                        {directionOptions.map(option => <option key={option.id} value={option.id} disabled={!supportsDirection(row, option.id, sourceId, destinationId)}>{option.label}</option>)}
                      </select>
                    </label>
                  </div>
                  <small>{row.path}</small>
                  <small>{md5Reason(row)}</small>
                </td>
                <td>{statePill(row.sourceState)}<HashBlock label="source md5" value={row.sourceMd5} /></td>
                <td>{statePill(row.destinationState)}<HashBlock label="destination md5" value={row.destinationMd5} /></td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}

function HashBlock({ label, value }) {
  return (
    <span className="hash-block" title={value || 'No MD5 available'}>
      <span>{label}</span>
      <code>{value || '-'}</code>
    </span>
  )
}

function ProgressModal({ progress, eyebrow, onClose }) {
  const failed = !!progress.error
  return (
    <div className="modal-backdrop">
      <section className="scan-modal">
        <header>
          <div>
            <span className="eyebrow">{eyebrow}</span>
            <h3>{failed ? (progress.failureTitle || 'Action failed') : progress.title}</h3>
          </div>
          {(failed || progress.done === 100) && <button className="link-button" onClick={onClose}>Close</button>}
        </header>
        <p>{failed ? progress.error : progress.stage}</p>
        <div className="progress-track">
          <div className="progress-fill" style={{ width: `${progress.done || 0}%` }} />
        </div>
        <small>{progress.done || 0}%</small>
      </section>
    </div>
  )
}

function UtilityPanel({ issues, doctor }) {
  if ((issues || []).length === 0 && !doctor) return null
  return (
    <section className="utility-panel">
      {(issues || []).length > 0 && <div><span className="eyebrow">Validation</span><strong>{issues.length} issue{issues.length === 1 ? '' : 's'}</strong></div>}
      {doctor && <div><span className="eyebrow">Doctor</span><strong>{(doctor.Tools || doctor.tools || []).length} checks loaded</strong></div>}
    </section>
  )
}

function Settings({ overview, vaults, vaultQuery, setVaultQuery, onLoadVaults, onSaveVault, onSignIn, configDraft, setConfigDraft, onSaveConfig, onBrowseLocalDir, busy }) {
  const filteredVaults = vaults.filter(v => v.name.toLowerCase().includes(vaultQuery.toLowerCase()))
  const update = (key, value) => setConfigDraft({ ...(configDraft || {}), [key]: value })
  const ensureVaultsLoaded = () => {
    if (!busy && vaults.length === 0) onLoadVaults()
  }
  return (
    <section>
      <SectionTitle title="Settings" subtitle="User config controls sources, enabled destinations, and monitoring." />
      <div className="settings">
        <label>Config</label><code>{overview.config?.path}</code>
        <label>Loaded</label><code>{overview.config?.loaded ? 'yes' : 'using defaults'}</code>
        <label>Local dir</label><code>{overview.config?.localDir}</code>
        <label>Vault</label><code>{overview.vault}</code>
        <label>Repository</label><code>{overview.repoDir}</code>
        <label>Monitoring</label><code>{overview.config?.monitoringEnabled ? `on · ${overview.config?.monitoringInterval}` : 'off'}</code>
      </div>
      {configDraft && (
        <div className="settings-panel">
          <h3>Edit config</h3>
          <div className="form-grid">
            <label>Local artifact dir</label>
            <div className="dir-picker">
              <input value={configDraft.localDir || ''} onChange={e => update('localDir', e.target.value)} placeholder="~/.config/skillz/agent/config" />
              <button disabled={busy} onClick={onBrowseLocalDir}>Browse</button>
            </div>

            <label>1Password source</label>
            <label className="check"><input type="checkbox" checked={!!configDraft.onePasswordEnabled} onChange={e => update('onePasswordEnabled', e.target.checked)} /> enabled</label>

            <label>1Password vault</label>
            <div className="vault-config-row">
              <input value={configDraft.onePasswordVault || ''} onChange={e => update('onePasswordVault', e.target.value)} />
              <div className="vault-picker">
                <input
                  value={vaultQuery}
                  onFocus={ensureVaultsLoaded}
                  onChange={e => {
                    setVaultQuery(e.target.value)
                    ensureVaultsLoaded()
                  }}
                  placeholder="Search vaults..."
                />
                <div className="vault-results">
                  {filteredVaults.map(vault => (
                    <button key={vault.id || vault.name} className="vault-row" onClick={() => {
                      update('onePasswordVault', vault.name)
                      setVaultQuery(vault.name)
                      onSaveVault(vault.name)
                    }}>
                      <strong>{vault.name}</strong>
                      <code>{vault.id}</code>
                    </button>
                  ))}
                  {vaults.length > 0 && filteredVaults.length === 0 && <p className="muted">No vaults match this search.</p>}
                  {vaults.length === 0 && <p className="muted">Focus here or click Load vaults to list available vaults.</p>}
                </div>
              </div>
              {!overview.opSignedIn && <button disabled={busy} onClick={onSignIn}>Sign in</button>}
              <button disabled={busy} onClick={onLoadVaults}>Load vaults</button>
            </div>

            <label>Local source</label>
            <label className="check"><input type="checkbox" checked={!!configDraft.localSourceEnabled} onChange={e => update('localSourceEnabled', e.target.checked)} /> enabled</label>

            <label>Claude destination</label>
            <div className="inline-field"><label className="check"><input type="checkbox" checked={!!configDraft.claudeEnabled} onChange={e => update('claudeEnabled', e.target.checked)} /> enabled</label><input value={configDraft.claudeHomeDir || ''} onChange={e => update('claudeHomeDir', e.target.value)} /></div>

            <label>Cursor destination</label>
            <div className="inline-field"><label className="check"><input type="checkbox" checked={!!configDraft.cursorEnabled} onChange={e => update('cursorEnabled', e.target.checked)} /> enabled</label><input value={configDraft.cursorHomeDir || ''} onChange={e => update('cursorHomeDir', e.target.value)} /></div>

            <label>Monitoring</label>
            <div className="inline-field"><label className="check"><input type="checkbox" checked={!!configDraft.monitoringEnabled} onChange={e => update('monitoringEnabled', e.target.checked)} /> enabled</label><input value={configDraft.monitoringInterval || ''} onChange={e => update('monitoringInterval', e.target.value)} placeholder="5m" /><label className="check"><input type="checkbox" checked={!!configDraft.monitoringWatchEnabled} onChange={e => update('monitoringWatchEnabled', e.target.checked)} /> watch files</label></div>
          </div>
          <div className="actions"><button disabled={busy} onClick={onSaveConfig}>Save all config</button></div>
        </div>
      )}
    </section>
  )
}

function SectionTitle({ title, subtitle }) {
  return <header className="section-title"><h2>{title}</h2><p>{subtitle}</p></header>
}

function buildEndpoints(overview, localItems) {
  const bySource = new Map((overview.sources || []).map(source => [source.id, source]))
  const targets = overview.targets || []
  return [
    {
      id: '1password',
      name: '1Password Secure Notes',
      kind: 'vault',
      enabled: bySource.get('1password')?.enabled ?? true,
      healthy: bySource.get('1password')?.healthy ?? overview.opSignedIn,
      count: bySource.get('1password')?.count || 0,
      description: 'Secure Notes in the configured 1Password vault.',
    },
    {
      id: 'local',
      name: 'Local shared folder',
      kind: 'folder',
      enabled: bySource.get('local')?.enabled ?? true,
      healthy: bySource.get('local')?.healthy ?? true,
      count: overview.artifact?.total || 0,
      description: 'The shared local corpus used as the offline cache.',
    },
    ...targets.map(target => ({
      id: target.id,
      name: label(target.name || target.id),
      kind: 'local tool',
      enabled: target.enabled,
      healthy: target.healthy && target.exists,
      count: (target.inSync || 0) + (target.changed || 0) + (target.missing || 0) + (target.extra || 0),
      description: target.homeDir || `Installed ${target.id} artifacts on this machine.`,
    })),
    {
      id: 'local-machine',
      name: 'Local Machine',
      kind: 'installed',
      enabled: true,
      healthy: true,
      count: localItems.length,
      description: 'All installed Claude and Cursor artifacts as one source.',
    },
  ]
}

function buildSyncRows({ sourceId, destinationId, artifacts, searchItems, plan, pushPlan, localItems }) {
  if (!sourceId || !destinationId || sourceId === destinationId) return []
  if (destinationId === '1password' || sourceId === '1password') {
    return onePasswordRows(sourceId, destinationId, plan, pushPlan, searchItems, localItems)
  }
  if (toolIDs.includes(destinationId)) {
    return planRows(destinationId, plan)
  }
  if (destinationId === 'local' && sourceId === '1password') {
    return searchItems.filter(item => item.source === '1password').map(item => ({
      id: `remote:${item.kind}:${item.name}:${item.path}`,
      kind: item.kind,
      name: item.name,
      path: item.path,
      action: item.state === 'available' ? 'copy' : 'skip',
      sourceState: item.state,
      destinationState: 'local cache',
      sourceMd5: item.contentMd5,
      destinationMd5: '',
    }))
  }
  if (sourceId === 'local') {
    return artifacts.map(item => ({
      id: `local:${item.kind}:${item.name}`,
      kind: item.kind,
      name: item.name,
      path: item.sharedPath,
      action: 'preview',
      sourceState: 'source',
      destinationState: 'choose a tool destination',
      sourceMd5: item.contentMd5,
      destinationMd5: '',
    }))
  }
  if (sourceId === 'local-machine') {
    return localItems.map(item => ({
      id: `machine:${item.tool}:${item.kind}:${item.name}`,
      kind: item.kind,
      name: item.name,
      path: item.path,
      action: 'preview',
      sourceState: item.tool,
      destinationState: 'unsupported route',
      sourceMd5: item.contentMd5,
      destinationMd5: '',
    }))
  }
  return []
}

function onePasswordRows(sourceId, destinationId, plan, pushPlan, searchItems, localItems) {
  const tool = toolIDs.includes(sourceId) ? sourceId : toolIDs.includes(destinationId) ? destinationId : ''
  if (!tool) {
    if (sourceId === 'local-machine' && destinationId === '1password') {
      return (pushPlan || []).map(push => ({
        id: `local-machine:1password:${push.tool}:${push.kind}:${push.name}`,
        pushId: push.id,
        kind: push.kind,
        name: push.name,
        path: push.path || push.title,
        action: push.action,
        sourceState: push.tool,
        destinationState: push.action,
        sourceMd5: push.localMd5,
        destinationMd5: push.sourceMd5,
      }))
    }
    if (sourceId === '1password' && destinationId === 'local') {
      return searchItems.filter(item => item.source === '1password').map(item => ({
        id: `remote:${item.kind}:${item.name}:${item.path}`,
        kind: item.kind,
        name: item.name,
        path: item.path,
        action: item.state === 'available' ? 'copy' : 'skip',
        sourceState: item.state,
        destinationState: 'local cache',
        sourceMd5: item.contentMd5,
        destinationMd5: '',
      }))
    }
    return []
  }
  const planByKey = new Map((plan?.operations || []).filter(op => op.tool === tool).map(op => [`${op.kind}/${op.name}`, op]))
  const pushByKey = new Map((pushPlan || []).filter(op => op.tool === tool).map(op => [`${op.kind}/${op.name}`, op]))
  const localByKey = new Map((localItems || []).filter(item => item.tool === tool).map(item => [`${item.kind}/${item.name}`, item]))
  const remoteByKey = new Map(
    (searchItems || [])
      .filter(item => item.source === '1password' && item.state === 'available')
      .filter(item => !tool || remoteRenderedMD5(item, tool))
      .map(item => [`${item.kind}/${item.name}`, item])
  )
  const keys = new Set([...planByKey.keys(), ...pushByKey.keys(), ...remoteByKey.keys()])
  return [...keys].sort().map(key => {
    const op = planByKey.get(key)
    const push = pushByKey.get(key)
    const local = localByKey.get(key)
    const remote = remoteByKey.get(key)
    const remoteRenderedMd5 = remoteRenderedMD5(remote, tool)
    const kind = op?.kind || push?.kind || remote?.kind || key.split('/')[0]
    const name = op?.name || push?.name || remote?.name || key.split('/')[1]
    const action = sourceId === '1password' ? actionFromRemoteToDestination(remote, op, local, remoteRenderedMd5) : (push?.action || 'skip')
    const sourceMissing = sourceId === '1password' && !remote && op?.action === 'remove'
    return {
      id: `${sourceId}:${destinationId}:${kind}:${name}`,
      planId: op ? planRowID(op) : '',
      pushId: push?.id || '',
      kind,
      name,
      path: op?.path || push?.path || push?.title || remote?.path || '',
      action,
      sourceState: sourceMissing ? 'missing from source' : sourceId === '1password' ? (remote || op ? 'vault item' : 'missing') : (push ? push.action : 'installed'),
      destinationState: destinationId === '1password' ? (push ? push.action : 'missing') : (op ? op.action : 'none'),
      sourceMd5: sourceMissing ? '' : sourceId === '1password' ? (remoteRenderedMd5 || remote?.contentMd5 || op?.expectedMd5 || push?.sourceMd5) : (push?.localMd5 || op?.installedMd5),
      destinationMd5: destinationId === '1password' ? push?.sourceMd5 : op?.installedMd5,
      sourceTextHash: sourceMissing ? '' : sourceId === '1password' ? remote?.contentHash : local?.contentHash,
      destinationTextHash: destinationId === '1password' ? remote?.contentHash : local?.contentHash,
    }
  })
}

function planRows(tool, plan) {
  return (plan?.operations || []).filter(op => op.tool === tool).map(op => ({
    id: planRowID(op),
    planId: planRowID(op),
    kind: op.kind,
    name: op.name,
    path: op.path,
    action: op.action,
    sourceState: 'local shared',
    destinationState: op.action,
    sourceMd5: op.expectedMd5 || op.expectedHash,
    destinationMd5: op.installedMd5 || op.installedHash,
  }))
}

function actionFromRemoteToDestination(remote, op, local, remoteRenderedMd5) {
  if (!remote) return op?.action || 'none'
  if (!local && !op?.installedMd5) return 'add'
  if (remote.contentHash && local?.contentHash && remote.contentHash === local.contentHash) return 'none'
  if ((remoteRenderedMd5 || remote.contentMd5) === op.installedMd5) return 'none'
  return 'update'
}

function remoteRenderedMD5(remote, tool) {
  return remote?.renderedMd5?.[tool] || ''
}

function filterSyncRows(rows, filter) {
  if (filter === 'all') return rows
  if (filter === 'actionable') return rows.filter(row => row.action !== 'none' && row.action !== 'skip')
  return rows.filter(row => row.action === filter)
}

function planRowID(op) {
  return `plan:${op.tool}:${op.kind}:${op.name}:${op.action}`
}

function defaultDirection(row, sourceId, destinationId) {
  if (row.action === 'none' || row.action === 'skip' || row.destinationState === 'unsupported route') return 'skip'
  if (destinationId === '1password' && row.pushId) return 'source-to-destination'
  if (toolIDs.includes(destinationId) && (row.planId || sourceId === '1password')) return 'source-to-destination'
  if (destinationId === 'local' && sourceId === '1password') return 'source-to-destination'
  return 'skip'
}

function supportsDirection(row, direction, sourceId, destinationId) {
  if (direction === 'skip') return true
  if (direction === 'source-to-destination') {
    if (destinationId === '1password') return !!row.pushId
    if (toolIDs.includes(destinationId)) return !!row.planId || sourceId === '1password'
    return destinationId === 'local' && sourceId === '1password'
  }
  if (direction === 'destination-to-source') {
    if (sourceId === '1password') return !!row.pushId
    if (toolIDs.includes(sourceId)) return !!row.planId
  }
  return false
}

function routeDescription(sourceId, destinationId) {
  if (sourceId === destinationId) return 'Pick two different endpoints.'
  if ((sourceId === '1password' && toolIDs.includes(destinationId)) || (destinationId === '1password' && toolIDs.includes(sourceId))) return 'Vault and local tool sync supports both directions when matching rows are available.'
  if (sourceId === 'local' && toolIDs.includes(destinationId)) return 'Install selected local shared artifacts into the chosen local tool.'
  if (sourceId === '1password' && destinationId === 'local') return 'Pull 1Password Secure Notes into the local shared folder.'
  return 'This route can be inspected now; sync support is limited to supported row directions.'
}

function endpointName(id, overview) {
  const endpoint = buildEndpoints(overview, []).find(item => item.id === id)
  return endpoint?.name || label(id || '')
}

function statePill(value) {
  const good = ['synced', 'in_sync', 'available', 'found', 'none', 'skip', 'source', 'vault item', 'local shared'].includes(String(value))
  return <span className={good ? 'pill good' : 'pill warn'}>{value || '-'}</span>
}

function md5Reason(row) {
  if (row.action === 'remove') return 'Destination has an extra item missing from the selected source.'
  if (row.sourceTextHash && row.destinationTextHash && row.sourceTextHash === row.destinationTextHash) return 'Content text matches.'
  if (row.sourceTextHash && row.destinationTextHash && row.sourceTextHash !== row.destinationTextHash) return 'Content text differs.'
  if (!row.sourceMd5 && !row.destinationMd5) return 'No MD5 yet. Refresh to compare artifact content.'
  if (!row.sourceMd5) return 'Source MD5 is missing.'
  if (!row.destinationMd5) return 'Destination MD5 is missing.'
  if (row.sourceMd5 === row.destinationMd5) return 'MD5 match.'
  return 'MD5 mismatch. Refresh or sync to reconcile.'
}

function label(text) {
  return String(text || '').split('-').map(part => part ? part[0].toUpperCase() + part.slice(1) : '').join(' ')
}

function short(hash) {
  return hash ? String(hash).slice(0, 12) : '-'
}

createRoot(document.getElementById('root')).render(<App />)
