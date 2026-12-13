import React, { useEffect, useMemo, useState } from 'react'
import {
  ArrowRight,
  Bell,
  Check,
  CheckCircle2,
  ClipboardList,
  RefreshCw,
  Search,
  Shield,
  ShieldAlert,
  Trash2,
  Users,
} from 'lucide-react'
import type { AlertRecord, AuditRecord, OverviewNode } from '../types'
import { api } from '../lib/api'
import { fmtDateTime, fmtRelative } from '../lib/format'
import { useI18n } from '../lib/i18n'

interface SecurityAuditViewProps {
  nodes: OverviewNode[]
  alerts: AlertRecord[]
  selectedNodeId: string
  onSelectNode: (id: string) => void
  onUpdated: () => void
  onOpenNetwork: () => void
}

function isPublicBind(addr: string): boolean {
  const a = (addr || '').trim()
  return a === '0.0.0.0' || a === '*' || a === '::' || a === '[::]'
}

function fmtAlertDuration(startTs: number, resolvedTs: number | null | undefined, L: (en: string, id: string) => string): string {
  if (!resolvedTs || resolvedTs < startTs) return ''
  const sec = Math.max(1, resolvedTs - startTs)
  if (sec < 60) return `${sec} ${L('sec', 'dtk')}`
  const mins = Math.floor(sec / 60)
  const rem = sec % 60
  if (mins < 60) return rem > 0 ? `${mins} ${L('min', 'mnt')} ${rem} ${L('sec', 'dtk')}` : `${mins} ${L('min', 'mnt')}`
  const hrs = Math.floor(mins / 60)
  const rmins = mins % 60
  return rmins > 0 ? `${hrs} ${L('hr', 'jam')} ${rmins} ${L('min', 'mnt')}` : `${hrs} ${L('hr', 'jam')}`
}

function formatPastDetail(detail: string): string {
  return detail
    .replace(/\bsaat ini\b/gi, 'sempat')
    .replace(/\bstate is\b/gi, 'was')
}

export const SecurityAuditView: React.FC<SecurityAuditViewProps> = ({
  nodes,
  alerts,
  selectedNodeId,
  onSelectNode,
  onUpdated,
  onOpenNetwork,
}) => {
  const { L } = useI18n()
  const activeId = selectedNodeId || nodes[0]?.id || ''
  const secNode = nodes.find((n) => n.id === activeId) || nodes[0]
  const sec = secNode?.live?.security

  const [alertFilter, setAlertFilter] = useState<'active' | 'resolved' | 'all'>('active')
  const [confirmClear, setConfirmClear] = useState(false)
  const [clearingResolved, setClearingResolved] = useState(false)
  const [audit, setAudit] = useState<AuditRecord[]>([])
  const [auditLoading, setAuditLoading] = useState(false)
  const [auditSearch, setAuditSearch] = useState('')

  const loadAudit = async () => {
    setAuditLoading(true)
    try {
      const r = await api.audit()
      setAudit(r.audit || [])
    } catch {
      // ignore
    } finally {
      setAuditLoading(false)
    }
  }

  useEffect(() => {
    loadAudit()
  }, [])

  const totalActiveSSH = nodes.reduce((acc, n) => acc + (n.live?.security?.active_ssh.length ?? 0), 0)
  const totalFailedSSH = nodes.reduce((acc, n) => acc + (n.live?.security?.failed_ssh_24h ?? 0), 0)
  const totalBanned = nodes.reduce((acc, n) => acc + (n.live?.security?.fail2ban_banned ?? 0), 0)
  const activeIncidents = alerts.filter((a) => a.status !== 'resolved').length
  const resolvedCount = alerts.length - activeIncidents
  const anyReboot = nodes.some((n) => n.live?.security?.reboot_required)

  const handleClearResolved = async () => {
    setClearingResolved(true)
    try {
      await api.clearResolvedAlerts()
      setConfirmClear(false)
      onUpdated()
      loadAudit()
    } finally {
      setClearingResolved(false)
    }
  }

  const filteredAlerts = useMemo(
    () =>
      alerts.filter((a) => {
        if (alertFilter === 'active') return a.status !== 'resolved'
        if (alertFilter === 'resolved') return a.status === 'resolved'
        return true
      }),
    [alerts, alertFilter]
  )

  const filteredAudit = useMemo(() => {
    const q = auditSearch.trim().toLowerCase()
    return audit.filter(
      (a) =>
        !q ||
        a.action.toLowerCase().includes(q) ||
        a.actor.toLowerCase().includes(q) ||
        a.target.toLowerCase().includes(q) ||
        (a.ip || '').toLowerCase().includes(q)
    )
  }, [audit, auditSearch])

  const publicPorts = (sec?.listening_ports ?? []).filter((p) => isPublicBind(p.address))

  return (
    <div className="space-y-6">
      {/* 1. Fleet Security Posture Machined KPI Rail */}
      <section className="aurora-card rounded-2xl grid grid-cols-2 lg:grid-cols-5 overflow-hidden">
        <div className="p-4 border-b border-r lg:border-b-0 border-[var(--border-subtle)]">
          <div className="text-[10.5px] font-mono uppercase tracking-wider text-[var(--text-muted)]">
            {L('Active Alerts', 'Peringatan Aktif')}
          </div>
          <div
            className={`text-xl font-bold font-mono mt-1 tabular ${
              activeIncidents > 0 ? 'text-amber-400' : 'text-[var(--text-primary)]'
            }`}
          >
            {activeIncidents}
          </div>
        </div>
        <div className="p-4 border-b lg:border-b-0 lg:border-r border-[var(--border-subtle)]">
          <div className="text-[10.5px] font-mono uppercase tracking-wider text-[var(--text-muted)]">
            {L('Active SSH Sessions', 'Sesi SSH Aktif')}
          </div>
          <div className="text-xl font-bold font-mono text-[var(--text-primary)] mt-1 tabular">
            {totalActiveSSH}
          </div>
        </div>
        <div className="p-4 border-b border-r lg:border-b-0 border-[var(--border-subtle)]">
          <div className="text-[10.5px] font-mono uppercase tracking-wider text-[var(--text-muted)]">
            {L('Failed SSH (24h)', 'SSH Gagal 24 Jam')}
          </div>
          <div
            className={`text-xl font-bold font-mono mt-1 tabular ${
              totalFailedSSH > 50 ? 'text-amber-400' : 'text-sky-400'
            }`}
          >
            {totalFailedSSH}
          </div>
        </div>
        <div className="p-4 border-b lg:border-b-0 lg:border-r border-[var(--border-subtle)]">
          <div className="text-[10.5px] font-mono uppercase tracking-wider text-[var(--text-muted)]">
            {L('Fail2ban Banned', 'Blokir Fail2ban')}
          </div>
          <div className="text-xl font-bold font-mono text-sky-300 mt-1 tabular">{totalBanned}</div>
        </div>
        <div className="p-4 col-span-2 lg:col-span-1">
          <div className="text-[10.5px] font-mono uppercase tracking-wider text-[var(--text-muted)]">
            {L('Reboot Status', 'Status Reboot')}
          </div>
          <div
            className={`text-sm font-bold font-mono mt-2 ${
              anyReboot ? 'text-amber-400' : 'text-sky-300'
            }`}
          >
            {anyReboot ? L('REQUIRED', 'DIPERLUKAN') : L('CLEAN', 'AMAN')}
          </div>
        </div>
      </section>

      {/* 2. Alert Engine & Incident History */}
      <section className="aurora-card rounded-2xl p-5 space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h3 className="text-sm font-semibold text-[var(--text-primary)] flex items-center gap-2">
              <Bell className="h-4 w-4 text-sky-400" />
              {L('System Alerts', 'Peringatan Sistem')}
            </h3>
            <p className="text-xs font-mono text-[var(--text-muted)] mt-0.5">
              {L(
                'Monitored: Spend >$0 · Node Offline · RAM/Disk · Service Down · SSL ≤14d · Idle <20%',
                'Dipantau: Biaya >$0 · Server Offline · RAM/Disk · Layanan Mati · SSL ≤14 hr · Idle <20%'
              )}
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <div className="inline-flex p-0.5 rounded-lg aurora-elevated text-[11px] font-mono">
              {(
                [
                  ['active', `${L('Active', 'Aktif')} (${activeIncidents})`],
                  ['resolved', `${L('Resolved', 'Teratasi')} (${resolvedCount})`],
                  ['all', `${L('All', 'Semua')} (${alerts.length})`],
                ] as const
              ).map(([k, lbl]) => (
                <button
                  key={k}
                  onClick={() => setAlertFilter(k)}
                  className={`px-2.5 py-1 rounded-md cursor-pointer whitespace-nowrap ${
                    alertFilter === k ? 'subtab-active' : 'text-[var(--text-secondary)]'
                  }`}
                >
                  {lbl}
                </button>
              ))}
            </div>

            {resolvedCount > 0 && alertFilter !== 'active' && (
              <button
                onClick={() => setConfirmClear(true)}
                disabled={clearingResolved}
                title={L('Clear resolved alert history', 'Bersihkan riwayat peringatan yang sudah teratasi')}
                className="px-2.5 py-1.5 rounded-lg text-[11px] font-mono font-medium bg-rose-500/12 border border-rose-500/30 text-rose-300 hover:bg-rose-500/20 hover:border-rose-400/45 inline-flex items-center gap-1.5 cursor-pointer disabled:opacity-50 transition-colors"
              >
                <Trash2 className="h-3 w-3" />
                {L('Clear', 'Bersihkan')}
              </button>
            )}
          </div>
        </div>

        {filteredAlerts.length === 0 ? (
          <div className="rounded-xl p-4 aurora-elevated flex items-center gap-3 text-xs text-[var(--text-secondary)]">
            <CheckCircle2 className="h-5 w-5 text-sky-400 shrink-0" />
            <span>
              {alertFilter === 'resolved'
                ? L(
                    'No resolved alert history yet.',
                    'Belum ada riwayat peringatan yang teratasi.'
                  )
                : L(
                    'No active alerts. All servers and services are operating normally.',
                    'Tidak ada peringatan aktif. Semua server dan layanan berjalan normal.'
                  )}
            </span>
          </div>
        ) : (
          <div className="divide-y divide-[var(--border-subtle)]">
            {filteredAlerts.slice(0, 15).map((a) => {
              const isResolved = a.status === 'resolved'
              const durLabel = isResolved ? fmtAlertDuration(a.ts, a.resolved_at, L) : ''
              return (
                <div key={a.id} className="py-3 flex flex-wrap items-center justify-between gap-3">
                  <div className="min-w-0 flex-1 space-y-1">
                    <div className="flex flex-wrap items-center gap-2 text-[11px] font-mono">
                      <span
                        className={`px-2 py-0.5 rounded font-bold uppercase ${
                          isResolved
                            ? 'bg-sky-400/12 text-sky-300'
                            : a.severity === 'critical'
                            ? 'bg-rose-500/15 text-rose-400'
                            : 'bg-amber-500/15 text-amber-400'
                        }`}
                      >
                        {isResolved
                          ? L('resolved', 'teratasi')
                          : a.severity === 'critical'
                          ? L('critical', 'kritis')
                          : L('warning', 'peringatan')}
                      </span>
                      <span className="text-cyan-400">{a.node_id || L('system', 'sistem')}</span>
                      <span className="text-[var(--text-muted)]">· {fmtRelative(a.updated_ts)}</span>
                      {durLabel && (
                        <span className="text-[var(--text-muted)]">
                          · {L('Duration', 'Durasi')} {durLabel}
                        </span>
                      )}
                    </div>
                    <div
                      className={`text-xs sm:text-sm font-semibold flex items-center gap-1.5 ${
                        isResolved ? 'text-[var(--text-secondary)]' : 'text-[var(--text-primary)]'
                      }`}
                    >
                      {isResolved ? (
                        <CheckCircle2 className="h-3.5 w-3.5 text-sky-400 shrink-0" />
                      ) : (
                        <ShieldAlert className="h-3.5 w-3.5 text-amber-400 shrink-0" />
                      )}
                      {a.title}
                    </div>
                    {isResolved ? (
                      <div className="text-xs space-y-0.5">
                        <div className="text-sky-300/90 font-medium">
                          {L('Recovered and operating normally.', 'Sudah pulih dan berjalan normal.')}
                        </div>
                        <div className="text-[11px] text-[var(--text-muted)]">
                          {L('Initial event:', 'Riwayat awal:')} {formatPastDetail(a.detail)}
                        </div>
                      </div>
                    ) : (
                      <div className="text-xs text-[var(--text-muted)]">{a.detail}</div>
                    )}
                  </div>
                  {a.status === 'active' && (
                    <button
                      onClick={async () => {
                        await api.ackAlert(a.id)
                        onUpdated()
                      }}
                      className="px-3 py-1.5 rounded-lg text-xs font-mono aurora-elevated inline-flex items-center gap-1 cursor-pointer"
                    >
                      <Check className="h-3.5 w-3.5 text-sky-400" /> {L('Acknowledge', 'Konfirmasi')}
                    </button>
                  )}
                </div>
              )
            })}
          </div>
        )}
      </section>

      {/* 3. Per-Node Host Security Inspector */}
      <section className="space-y-3.5">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--text-muted)] flex items-center gap-2">
            <Shield className="h-3.5 w-3.5 text-sky-400" />
            {L('Host Security Inspector', 'Detail Keamanan Server')}
          </h3>

          {nodes.length > 1 && (
            <div className="inline-flex p-1 rounded-xl aurora-elevated">
              {nodes.map((n) => (
                <button
                  key={n.id}
                  onClick={() => onSelectNode(n.id)}
                  className={`px-3 py-1 rounded-lg text-xs font-mono font-semibold cursor-pointer transition-colors ${
                    n.id === secNode?.id ? 'seg-active' : 'border border-transparent text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
                  }`}
                >
                  {n.id}
                </button>
              ))}
            </div>
          )}
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-12 gap-4">
          {/* Active SSH + Fail2ban */}
          <div className="lg:col-span-6 aurora-card rounded-2xl p-5 space-y-4">
            <div className="grid grid-cols-3 gap-2.5 text-xs font-mono">
              <div className="aurora-elevated rounded-xl p-3">
                <div className="text-[10px] text-[var(--text-muted)]">FAIL2BAN</div>
                <div className="text-xs sm:text-sm font-bold text-sky-300 mt-1">
                  {sec?.fail2ban_status || '—'} ({sec?.fail2ban_banned ?? 0})
                </div>
              </div>
              <div className="aurora-elevated rounded-xl p-3">
                <div className="text-[10px] text-[var(--text-muted)]">
                  {L('FAILED 24H', 'GAGAL 24 JAM')}
                </div>
                <div className="text-sm font-bold text-[var(--text-primary)] mt-1">
                  {sec?.failed_ssh_24h ?? 0}
                </div>
              </div>
              <div className="aurora-elevated rounded-xl p-3">
                <div className="text-[10px] text-[var(--text-muted)]">REBOOT</div>
                <div
                  className={`text-xs sm:text-sm font-bold mt-1 ${
                    sec?.reboot_required ? 'text-amber-400' : 'text-sky-300'
                  }`}
                >
                  {sec?.reboot_required ? L('NEEDED', 'PERLU') : L('CLEAN', 'AMAN')}
                </div>
              </div>
            </div>

            <div className="space-y-2">
              <div className="text-xs font-semibold text-[var(--text-primary)] flex items-center gap-1.5">
                <Users className="h-3.5 w-3.5 text-cyan-400" />{' '}
                {L('Active SSH Sessions', 'Sesi SSH Aktif')} · {secNode?.id}
              </div>
              {!sec || sec.active_ssh.length === 0 ? (
                <div className="aurora-elevated rounded-xl px-3.5 py-3 text-xs font-mono text-[var(--text-muted)]">
                  {L('No active SSH sessions right now.', 'Tidak ada sesi SSH aktif saat ini.')}
                </div>
              ) : (
                sec.active_ssh.map((s, i) => (
                  <div
                    key={i}
                    className="aurora-elevated rounded-xl px-3.5 py-2.5 text-xs font-mono flex items-center justify-between gap-2"
                  >
                    <span className="truncate">
                      <strong className="text-cyan-400">{s.user}</strong> · {s.tty} · {s.from || 'local'}
                    </span>
                    <span className="text-[var(--text-muted)] shrink-0">{s.login_time}</span>
                  </div>
                ))
              )}
            </div>
          </div>

          {/* Public-Exposed Surface Summary */}
          <div className="lg:col-span-6 aurora-card rounded-2xl p-5 space-y-3.5">
            <div className="flex items-center justify-between gap-2">
              <h4 className="text-xs font-semibold text-[var(--text-primary)]">
                {L('Public Listening Ports', 'Port Terbuka Publik')} ·{' '}
                <span className="font-mono text-cyan-400">{secNode?.id}</span>
              </h4>
              <button
                onClick={onOpenNetwork}
                className="text-xs font-mono text-cyan-400 hover:text-cyan-300 inline-flex items-center gap-1 cursor-pointer"
              >
                {L('All Ports', 'Semua Port')} <ArrowRight className="h-3 w-3" />
              </button>
            </div>

            {publicPorts.length === 0 ? (
              <div className="aurora-elevated rounded-xl p-4 text-xs font-mono text-[var(--text-muted)]">
                {L('No public-facing ports detected.', 'Tidak ada port publik terdeteksi.')}
              </div>
            ) : (
              <div className="max-h-52 overflow-auto">
                <table className="w-full text-left text-xs font-mono">
                  <thead>
                    <tr className="border-b border-[var(--border-subtle)] text-[11px] text-[var(--text-muted)]">
                      <th className="py-1.5 pr-3">{L('Proto', 'Protokol')}</th>
                      <th className="py-1.5 pr-3">{L('Address', 'Alamat')}</th>
                      <th className="py-1.5 pr-3">Port</th>
                      <th className="py-1.5">{L('Process', 'Proses')}</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[var(--border-subtle)]">
                    {publicPorts.map((p, i) => (
                      <tr key={i} className="hover-row">
                        <td className="py-1.5 pr-3 uppercase text-[var(--text-muted)]">{p.proto}</td>
                        <td className="py-1.5 pr-3 text-[var(--text-secondary)]">{p.address}</td>
                        <td className="py-1.5 pr-3 font-bold text-[var(--text-primary)]">{p.port}</td>
                        <td className="py-1.5 text-cyan-400 truncate max-w-[160px]">{p.process || '—'}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </div>
      </section>

      {/* 4. Searchable Immutable Operator Audit Log */}
      <section className="aurora-card rounded-2xl p-5 space-y-3.5">
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
          <h4 className="text-sm font-semibold text-[var(--text-primary)] flex items-center gap-2">
            <ClipboardList className="h-4 w-4 text-sky-400" />
            {L('Operator Audit Trail', 'Riwayat Audit Operator')}
          </h4>

          <div className="flex items-center gap-2">
            <div className="relative flex-1 sm:w-56">
              <Search className="h-3.5 w-3.5 text-[var(--text-muted)] absolute left-2.5 top-1/2 -translate-y-1/2" />
              <input
                value={auditSearch}
                onChange={(e) => setAuditSearch(e.target.value)}
                placeholder={L('Search action, actor, target...', 'Cari aksi, operator, target...')}
                className="w-full pl-8 pr-3 py-1.5 rounded-xl text-xs font-mono aurora-elevated text-[var(--text-primary)] focus:outline-none focus:border-cyan-500"
              />
            </div>
            <button
              onClick={loadAudit}
              title={L('Reload audit log', 'Muat ulang riwayat audit')}
              className="p-2 rounded-xl aurora-elevated text-[var(--text-secondary)] hover:text-cyan-400 cursor-pointer"
            >
              <RefreshCw className={`h-3.5 w-3.5 ${auditLoading ? 'animate-spin text-cyan-400' : ''}`} />
            </button>
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs font-mono">
            <thead>
              <tr className="border-b border-[var(--border-subtle)] text-[11px] text-[var(--text-muted)]">
                <th className="py-2 pr-3">{L('Time', 'Waktu')}</th>
                <th className="py-2 pr-3">{L('Actor', 'Operator')}</th>
                <th className="py-2 pr-3">{L('Action', 'Aksi')}</th>
                <th className="py-2 pr-3">Target</th>
                <th className="py-2 pr-3 hidden md:table-cell">IP</th>
                <th className="py-2">{L('Result', 'Hasil')}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--border-subtle)]">
              {filteredAudit.slice(0, 40).map((a) => (
                <tr key={a.id} className="hover-row">
                  <td className="py-2 pr-3 text-[var(--text-muted)] whitespace-nowrap">{fmtDateTime(a.ts)}</td>
                  <td className="py-2 pr-3 text-[var(--text-primary)]">{a.actor}</td>
                  <td className="py-2 pr-3 text-cyan-400">{a.action}</td>
                  <td className="py-2 pr-3 text-[var(--text-secondary)]">{a.target}</td>
                  <td className="py-2 pr-3 text-[var(--text-muted)] hidden md:table-cell">{a.ip || '—'}</td>
                  <td className="py-2">
                    <span className={a.result === 'ok' ? 'text-sky-300' : 'text-rose-400'}>
                      {a.result}
                    </span>
                  </td>
                </tr>
              ))}
              {filteredAudit.length === 0 && (
                <tr>
                  <td colSpan={6} className="py-6 text-center text-[var(--text-muted)]">
                    {L('No matching audit events.', 'Tidak ada log audit yang cocok.')}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </section>
      {/* Clear Resolved Alerts Confirmation Modal */}
      {confirmClear && (
        <div
          className="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4"
          onClick={() => !clearingResolved && setConfirmClear(false)}
        >
          <div
            className="aurora-overlay rounded-2xl w-full max-w-sm p-5 space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div>
              <h4 className="text-sm font-bold text-[var(--text-primary)]">
                {L('Clear Resolved Alert History?', 'Bersihkan Riwayat Peringatan?')}
              </h4>
              <p className="text-xs text-[var(--text-secondary)] mt-1 leading-relaxed">
                {L(
                  `This will permanently delete ${resolvedCount} resolved alert record${resolvedCount > 1 ? 's' : ''}. Active alerts are not affected.`,
                  `Tindakan ini akan menghapus permanen ${resolvedCount} riwayat peringatan yang sudah teratasi. Peringatan aktif tidak terpengaruh.`
                )}
              </p>
            </div>
            <div className="flex justify-end gap-2">
              <button
                onClick={() => setConfirmClear(false)}
                disabled={clearingResolved}
                className="px-3.5 py-2 rounded-xl text-xs aurora-elevated text-[var(--text-secondary)] cursor-pointer disabled:opacity-50"
              >
                {L('Cancel', 'Batal')}
              </button>
              <button
                onClick={handleClearResolved}
                disabled={clearingResolved}
                className="px-4 py-2 rounded-xl text-xs font-semibold bg-rose-500 hover:bg-rose-400 text-white cursor-pointer disabled:opacity-50"
              >
                {clearingResolved ? L('Clearing...', 'Menghapus...') : L('Clear History', 'Hapus Riwayat')}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
