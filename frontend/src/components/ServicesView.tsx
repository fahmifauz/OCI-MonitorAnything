import React, { useEffect, useState } from 'react'
import {
  CheckCircle2,
  Copy,
  FileText,
  Play,
  RefreshCw,
  RotateCw,
  Search,
  Terminal,
  X,
  XCircle,
} from 'lucide-react'
import type { OverviewNode, ServiceInfo } from '../types'
import { api } from '../lib/api'
import { fmtBytes, fmtUptime } from '../lib/format'
import { useI18n } from '../lib/i18n'
import { InfraTabs } from './InfraTabs'

interface ServicesViewProps {
  nodes: OverviewNode[]
  selectedNodeId: string
  onSelectNode: (id: string) => void
  hideNodeSwitcher?: boolean
  initialUnit?: string
}

export const ServicesView: React.FC<ServicesViewProps> = ({
  nodes,
  selectedNodeId,
  onSelectNode,
  hideNodeSwitcher = false,
  initialUnit = '',
}) => {
  const { L } = useI18n()
  const activeId = selectedNodeId || nodes[0]?.id || ''
  const node = nodes.find((n) => n.id === activeId) || nodes[0]
  const services = node?.live?.services ?? []

  const [filter, setFilter] = useState('')
  const [statusFilter, setStatusFilter] = useState<'all' | 'active' | 'issues'>('all')
  const [selectedUnit, setSelectedUnit] = useState(initialUnit)
  const [logLines, setLogLines] = useState<string[]>([])
  const [logCount, setLogCount] = useState(100)
  const [logSearch, setLogSearch] = useState('')
  const [logLevel, setLogLevel] = useState<'all' | 'error' | 'warn'>('all')
  const [logLoading, setLogLoading] = useState(false)
  const [logError, setLogError] = useState('')
  const [autoTail, setAutoTail] = useState(false)
  const [copied, setCopied] = useState(false)
  const [confirmSvc, setConfirmSvc] = useState<ServiceInfo | null>(null)
  const [busy, setBusy] = useState(false)
  const [toast, setToast] = useState<{ ok: boolean; msg: string } | null>(null)

  useEffect(() => {
    if (initialUnit) {
      setSelectedUnit(initialUnit)
    }
  }, [initialUnit, activeId])

  useEffect(() => {
    if (services.length > 0 && !services.some((s) => s.unit === selectedUnit)) {
      setSelectedUnit(services[0].unit)
    }
  }, [activeId, services.length])

  const fetchLogs = async (unit = selectedUnit) => {
    if (!activeId || !unit) return
    setLogLoading(true)
    setLogError('')
    try {
      const res = await api.nodeLogs(activeId, unit, logCount, logSearch)
      setLogLines(res.lines || [])
    } catch (err) {
      setLogError(err instanceof Error ? err.message : L('Failed to load journalctl logs', 'Gagal memuat log journalctl'))
      setLogLines([])
    } finally {
      setLogLoading(false)
    }
  }

  useEffect(() => {
    if (selectedUnit) fetchLogs(selectedUnit)
  }, [activeId, selectedUnit, logCount])

  useEffect(() => {
    if (!autoTail || !selectedUnit) return
    const id = window.setInterval(() => fetchLogs(selectedUnit), 4000)
    return () => window.clearInterval(id)
  }, [autoTail, activeId, selectedUnit, logCount, logSearch])

  const doRestart = async () => {
    if (!confirmSvc || !activeId) return
    setBusy(true)
    setToast(null)
    try {
      const res = await api.serviceAction(activeId, confirmSvc.unit, 'restart')
      setToast({
        ok: true,
        msg: L(
          `Restarted ${confirmSvc.unit} on ${activeId} (${res.service?.active_state ?? 'active'}).`,
          `Restart ${confirmSvc.unit} di ${activeId} berhasil (${res.service?.active_state ?? 'active'}).`
        ),
      })
      setConfirmSvc(null)
      if (selectedUnit === confirmSvc.unit) fetchLogs(confirmSvc.unit)
    } catch (err) {
      setToast({ ok: false, msg: err instanceof Error ? err.message : L('Restart failed', 'Restart gagal') })
      setConfirmSvc(null)
    } finally {
      setBusy(false)
    }
  }

  const activeCount = services.filter((s) => s.active_state === 'active').length
  const issueCount = services.length - activeCount
  const totalSvcRam = services.reduce((acc, s) => acc + (s.memory_bytes || 0), 0)

  const filtered = services.filter((s) => {
    if (statusFilter === 'active' && s.active_state !== 'active') return false
    if (statusFilter === 'issues' && s.active_state === 'active') return false
    const q = filter.trim().toLowerCase()
    if (!q) return true
    return s.unit.toLowerCase().includes(q) || s.display_name.toLowerCase().includes(q)
  })

  const visibleLogs = logLines.filter((line) => {
    if (logLevel === 'all') return true
    const l = line.toLowerCase()
    if (logLevel === 'error') return l.includes('error') || l.includes('failed') || l.includes('crit') || l.includes('fatal')
    return l.includes('warn') || l.includes('error') || l.includes('failed')
  })

  const tabOptions = nodes.map((n) => ({
    id: n.id,
    label: n.id,
    statusDot: n.status as 'online' | 'offline',
    meta: String(n.live?.services?.length ?? 0),
  }))

  return (
    <div className="space-y-5">
      {!hideNodeSwitcher && (
        <InfraTabs
          tabs={tabOptions}
          activeId={activeId}
          onChange={onSelectNode}
          rightSlot={
            <div className="relative w-full sm:w-60">
              <Search className="h-3.5 w-3.5 text-[var(--text-muted)] absolute left-3 top-1/2 -translate-y-1/2" />
              <input
                type="text"
                value={filter}
                onChange={(e) => setFilter(e.target.value)}
                placeholder={L('Search systemd services...', 'Cari layanan systemd...')}
                className="w-full pl-8 pr-3 py-1.5 rounded-lg text-xs font-mono aurora-elevated text-[var(--text-primary)] focus:outline-none focus:border-cyan-500"
              />
            </div>
          }
        />
      )}

      {/* Service Fleet KPI Strip + Status Filter */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
        <div className="grid grid-cols-3 gap-2.5 sm:gap-3 flex-1">
          <div className="aurora-card rounded-2xl p-3 sm:p-3.5">
            <div className="text-[10px] font-mono uppercase tracking-wider text-[var(--text-muted)]">
              {L('Active Services', 'Layanan Aktif')}
            </div>
            <div className="text-base sm:text-lg font-bold font-mono text-emerald-400 mt-0.5">
              {activeCount}/{services.length}
            </div>
          </div>
          <div className="aurora-card rounded-2xl p-3 sm:p-3.5">
            <div className="text-[10px] font-mono uppercase tracking-wider text-[var(--text-muted)]">
              {L('Service Memory', 'Memori Layanan')}
            </div>
            <div className="text-base sm:text-lg font-bold font-mono text-cyan-400 mt-0.5">
              {fmtBytes(totalSvcRam)}
            </div>
          </div>
          <div className="aurora-card rounded-2xl p-3 sm:p-3.5">
            <div className="text-[10px] font-mono uppercase tracking-wider text-[var(--text-muted)]">
              {L('Issues', 'Bermasalah')}
            </div>
            <div
              className={`text-base sm:text-lg font-bold font-mono mt-0.5 ${
                issueCount > 0 ? 'text-rose-400' : 'text-[var(--text-primary)]'
              }`}
            >
              {issueCount}
            </div>
          </div>
        </div>

        <div className="inline-flex p-1 rounded-xl aurora-elevated text-xs font-mono self-start sm:self-center shrink-0">
          {(
            [
              ['all', `${L('All', 'Semua')} (${services.length})`],
              ['active', `${L('Active', 'Aktif')} (${activeCount})`],
              ['issues', `${L('Issues', 'Gangguan')} (${issueCount})`],
            ] as const
          ).map(([k, lbl]) => (
            <button
              key={k}
              onClick={() => setStatusFilter(k)}
              className={`px-2.5 py-1.5 rounded-lg cursor-pointer whitespace-nowrap ${
                statusFilter === k ? 'subtab-active' : 'text-[var(--text-secondary)]'
              }`}
            >
              {lbl}
            </button>
          ))}
        </div>
      </div>

      {toast && (
        <div
          className={`rounded-xl px-4 py-2.5 text-xs font-mono flex items-center justify-between border ${
            toast.ok
              ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-300'
              : 'bg-rose-500/10 border-rose-500/30 text-rose-300'
          }`}
        >
          <span>{toast.msg}</span>
          <button onClick={() => setToast(null)} className="cursor-pointer opacity-70 hover:opacity-100">
            <X className="h-3.5 w-3.5" />
          </button>
        </div>
      )}

      {/* Desktop 12-Col Split: Service Table (Left 5) + Live Terminal (Right 7) */}
      <div className="grid grid-cols-1 xl:grid-cols-12 gap-4 items-start">
        <div className="xl:col-span-5 aurora-card rounded-2xl overflow-hidden">
          <div className="px-4 py-3 border-b border-[var(--border-subtle)] flex items-center justify-between text-xs">
            <span className="font-semibold text-[var(--text-primary)]">
              {L('Services List', 'Daftar Layanan')} · <span className="font-mono text-cyan-400">{activeId}</span>
            </span>
            <span className="font-mono text-[var(--text-muted)]">
              {filtered.length} {L('units', 'unit')}
            </span>
          </div>

          <div className="divide-y divide-[var(--border-subtle)] max-h-[520px] overflow-y-auto">
            {filtered.map((svc) => {
              const up = svc.active_state === 'active'
              const active = svc.unit === selectedUnit
              return (
                <div
                  key={svc.unit}
                  onClick={() => setSelectedUnit(svc.unit)}
                  className={`px-4 py-3 flex items-center justify-between gap-2.5 cursor-pointer transition-colors ${
                    active ? 'bg-violet-500/12' : 'hover-row'
                  }`}
                >
                  <div className="flex items-start gap-2.5 min-w-0">
                    {up ? (
                      <CheckCircle2 className="h-4 w-4 text-emerald-400 shrink-0 mt-0.5" />
                    ) : (
                      <XCircle className="h-4 w-4 text-rose-400 shrink-0 mt-0.5" />
                    )}
                    <div className="min-w-0">
                      <div className="text-xs sm:text-sm font-semibold text-[var(--text-primary)] truncate">
                        {svc.display_name}
                      </div>
                      <div className="text-[11px] font-mono text-[var(--text-muted)] truncate">
                        {svc.unit} · {svc.memory_bytes > 0 ? fmtBytes(svc.memory_bytes) : '—'} ·{' '}
                        {L('Up', 'Aktif')} {fmtUptime(svc.uptime_sec)}
                      </div>
                    </div>
                  </div>

                  <div className="flex items-center gap-1.5 shrink-0">
                    <button
                      onClick={(e) => {
                        e.stopPropagation()
                        setSelectedUnit(svc.unit)
                      }}
                      className={`px-2 py-1 rounded-lg text-[11px] font-mono border cursor-pointer inline-flex items-center gap-1 ${
                        active
                          ? 'bg-cyan-500/15 border-cyan-500/40 text-cyan-300'
                          : 'aurora-elevated text-[var(--text-secondary)]'
                      }`}
                    >
                      <FileText className="h-3 w-3" /> {L('Logs', 'Log')}
                    </button>
                    {svc.can_control && (
                      <button
                        onClick={(e) => {
                          e.stopPropagation()
                          setConfirmSvc(svc)
                        }}
                        title={L(`Restart ${svc.unit}`, `Mulai ulang ${svc.unit}`)}
                        className="p-1.5 rounded-lg bg-amber-500/10 hover:bg-amber-500/20 border border-amber-500/30 text-amber-400 cursor-pointer"
                      >
                        <RotateCw className="h-3.5 w-3.5" />
                      </button>
                    )}
                  </div>
                </div>
              )
            })}
          </div>
        </div>

        {/* Live Journalctl Terminal */}
        <div className="xl:col-span-7 aurora-card rounded-2xl overflow-hidden">
          <div className="px-4 py-3 border-b border-[var(--border-subtle)] flex flex-wrap items-center justify-between gap-2 aurora-elevated">
            <div className="flex items-center gap-2 min-w-0">
              <Terminal className="h-4 w-4 text-cyan-400 shrink-0" />
              <span className="text-xs font-mono font-semibold text-[var(--text-primary)] truncate">
                {activeId} / {selectedUnit || L('select unit', 'pilih unit')}
              </span>
            </div>

            <div className="flex flex-wrap items-center gap-1.5">
              <div className="inline-flex p-0.5 rounded-lg bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[11px] font-mono">
                {(
                  [
                    ['all', L('All', 'Semua')],
                    ['warn', L('Warn+', 'Peringatan+')],
                    ['error', L('Error', 'Galat')],
                  ] as const
                ).map(([lv, lbl]) => (
                  <button
                    key={lv}
                    onClick={() => setLogLevel(lv)}
                    className={`px-2 py-0.5 rounded-md cursor-pointer ${
                      logLevel === lv ? 'subtab-active' : 'text-[var(--text-muted)]'
                    }`}
                  >
                    {lbl}
                  </button>
                ))}
              </div>

              <form
                onSubmit={(e) => {
                  e.preventDefault()
                  fetchLogs()
                }}
              >
                <input
                  type="text"
                  value={logSearch}
                  onChange={(e) => setLogSearch(e.target.value)}
                  placeholder={L('grep logs...', 'cari teks log...')}
                  className="w-28 sm:w-36 px-2.5 py-1 rounded-lg text-xs font-mono bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)] focus:outline-none focus:border-cyan-500"
                />
              </form>

              <select
                value={logCount}
                onChange={(e) => setLogCount(Number(e.target.value))}
                className="px-2 py-1 rounded-lg text-xs font-mono bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)]"
              >
                <option value={50}>50</option>
                <option value={100}>100</option>
                <option value={250}>250</option>
              </select>

              <button
                onClick={() => setAutoTail((v) => !v)}
                className={`px-2.5 py-1 rounded-lg text-xs font-mono inline-flex items-center gap-1 border cursor-pointer ${
                  autoTail
                    ? 'bg-emerald-500/15 border-emerald-500/40 text-emerald-400'
                    : 'bg-[var(--bg-surface)] border-[var(--border-subtle)] text-[var(--text-secondary)]'
                }`}
              >
                <Play className="h-3 w-3" /> {autoTail ? L('Live', 'Otomatis') : L('Tail', 'Pantau')}
              </button>

              <button
                onClick={() => fetchLogs()}
                className="p-1.5 rounded-lg bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:text-cyan-400 cursor-pointer"
                title={L('Reload logs', 'Muat ulang log')}
              >
                <RefreshCw className={`h-3.5 w-3.5 ${logLoading ? 'animate-spin text-cyan-400' : ''}`} />
              </button>

              <button
                onClick={() => {
                  navigator.clipboard?.writeText(logLines.join('\n'))
                  setCopied(true)
                  setTimeout(() => setCopied(false), 1400)
                }}
                className="px-2 py-1 rounded-lg text-xs font-mono bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] inline-flex items-center gap-1 cursor-pointer"
              >
                <Copy className="h-3 w-3" /> {copied ? L('Copied', 'Tersalin') : L('Copy', 'Salin')}
              </button>
            </div>
          </div>

          <div className="bg-[#050710] text-slate-300 font-mono text-[11px] leading-relaxed p-4 h-[460px] overflow-auto">
            {logError ? (
              <div className="text-rose-400">{logError}</div>
            ) : visibleLogs.length === 0 ? (
              <div className="text-slate-500">
                {logLoading
                  ? L('Loading journalctl logs...', 'Memuat log journalctl...')
                  : logLevel !== 'all'
                  ? L(
                      `No ${logLevel.toUpperCase()} log lines in the last ${logLines.length} lines.`,
                      `Tidak ada baris log berlevel ${logLevel.toUpperCase()} dalam ${logLines.length} baris terakhir.`
                    )
                  : L('No log lines available.', 'Belum ada baris log.')}
              </div>
            ) : (
              visibleLogs.map((line, i) => {
                const l = line.toLowerCase()
                const tone =
                  l.includes('error') || l.includes('failed') || l.includes('crit')
                    ? 'text-rose-400'
                    : l.includes('warn')
                    ? 'text-amber-300'
                    : 'text-slate-300'
                return (
                  <div key={i} className={`whitespace-pre-wrap break-all hover:bg-white/5 px-1 rounded ${tone}`}>
                    {line}
                  </div>
                )
              })
            )}
          </div>
        </div>
      </div>

      {/* Confirmation Modal */}
      {confirmSvc && (
        <div className="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4">
          <div className="aurora-overlay rounded-2xl w-full max-w-md p-5 space-y-4">
            <div className="flex items-start justify-between gap-2">
              <div>
                <h3 className="text-base font-bold text-[var(--text-primary)]">
                  {L('Confirm Service Restart', 'Konfirmasi Mulai Ulang Layanan')}
                </h3>
                <p className="text-xs text-[var(--text-secondary)] mt-1">
                  {L(
                    'Executed safely via agent RPC and recorded in the Audit Trail.',
                    'Eksekusi dilakukan secara aman dan otomatis dicatat pada Riwayat Audit.'
                  )}
                </p>
              </div>
              <button onClick={() => setConfirmSvc(null)} className="text-[var(--text-muted)] cursor-pointer">
                <X className="h-4 w-4" />
              </button>
            </div>

            <div className="aurora-elevated rounded-xl p-3.5 font-mono text-xs space-y-1">
              <div>
                <span className="text-[var(--text-muted)]">Server:</span>{' '}
                <span className="text-cyan-400 font-semibold">{activeId}</span>
              </div>
              <div>
                <span className="text-[var(--text-muted)]">{L('Service:', 'Layanan:')}</span>{' '}
                <span className="text-[var(--text-primary)] font-semibold">{confirmSvc.unit}</span>
              </div>
            </div>

            <div className="flex justify-end gap-2">
              <button
                onClick={() => setConfirmSvc(null)}
                className="px-3.5 py-2 rounded-xl text-xs aurora-elevated text-[var(--text-secondary)] cursor-pointer"
              >
                {L('Cancel', 'Batal')}
              </button>
              <button
                onClick={doRestart}
                disabled={busy}
                className="px-4 py-2 rounded-xl text-xs font-semibold bg-amber-500 hover:bg-amber-400 text-slate-950 disabled:opacity-50 cursor-pointer"
              >
                {busy ? L('Restarting...', 'Memproses...') : L('Restart Now', 'Mulai Ulang Sekarang')}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
