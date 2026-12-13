import React, { useState } from 'react'
import {
  BellRing,
  CalendarCheck,
  CheckCircle2,
  Globe,
  Play,
  RefreshCw,
  Send,
  Server,
  Terminal,
  Trash2,
  Wrench,
  XCircle,
} from 'lucide-react'
import type { OverviewNode } from '../types'
import { api } from '../lib/api'
import { fmtBytes, fmtUptime } from '../lib/format'
import { useI18n } from '../lib/i18n'

interface RunbooksViewProps {
  nodes: OverviewNode[]
  botUsername?: string
  telegramConfigured: boolean
  telegramEnabled: boolean
  onUpdated: () => void
  onNotify: (msg: string) => void
  onOpenUnitLogs: (nodeId: string, unit: string) => void
}

interface ExecEntry {
  id: number
  ts: string
  action: string
  target: string
  ok: boolean
  output: string
}

const CORE_DAEMONS = [
  'oci-monitor-anything-hub.service',
  'oci-monitor-anything-agent.service',
  'neveridle.service',
  'nginx.service',
  'caddy.service',
  'fail2ban.service',
  'docker.service',
]

export const RunbooksView: React.FC<RunbooksViewProps> = ({
  nodes,
  botUsername = '',
  telegramConfigured,
  telegramEnabled,
  onUpdated,
  onNotify,
  onOpenUnitLogs,
}) => {
  const { lang, L } = useI18n()
  const [busyKey, setBusyKey] = useState('')
  const [consoleLog, setConsoleLog] = useState<ExecEntry[]>([])

  const botTag = botUsername ? ` (@${botUsername})` : ''

  const runOp = async (
    key: string,
    actionLabel: string,
    target: string,
    fn: () => Promise<string>
  ) => {
    setBusyKey(key)
    const now = new Date().toLocaleTimeString(lang === 'id' ? 'id-ID' : 'en-US', { hour12: false })
    try {
      const output = await fn()
      setConsoleLog((prev) => [
        { id: Date.now(), ts: now, action: actionLabel, target, ok: true, output },
        ...prev.slice(0, 14),
      ])
      onNotify(output)
      onUpdated()
    } catch (err) {
      const output = err instanceof Error ? err.message : L('Execution failed', 'Eksekusi gagal')
      setConsoleLog((prev) => [
        { id: Date.now(), ts: now, action: actionLabel, target, ok: false, output },
        ...prev.slice(0, 14),
      ])
      onNotify(`Error: ${output}`)
    } finally {
      setBusyKey('')
    }
  }

  const fleetDaemons = nodes.flatMap((n) => {
    const svcs = n.live?.services ?? []
    const core = svcs.filter((s) => CORE_DAEMONS.includes(s.unit))
    const chosen = core.length > 0 ? core : svcs.slice(0, 6)
    return chosen.map((s) => ({ nodeId: n.id, svc: s }))
  })

  const nodeNamesLabel = nodes.map((n) => n.id).join(' + ') || 'fleet'

  return (
    <div className="space-y-6">
      {/* 1. Fleet-Wide Actions */}
      <section className="space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--text-muted)] flex items-center gap-2">
            <Wrench className="h-3.5 w-3.5 text-cyan-400" />
            {L('Fleet-Wide Actions', 'Aksi Semua Server')}
          </h2>
          <span className="inline-flex items-center gap-1.5 text-[11px] font-mono text-sky-300">
            <span className={`h-1.5 w-1.5 rounded-full ${telegramEnabled ? 'dot-live' : 'bg-slate-400'}`} />
            Telegram Bot{' '}
            {telegramEnabled
              ? `${L('Active', 'Aktif')}${botTag}`
              : telegramConfigured
              ? L('Standby', 'Siaga')
              : L('Disabled', 'Nonaktif')}
          </span>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-5 gap-3.5">
          <RunbookCard
            title={L('Telegram Visual Digest', 'Laporan Visual Telegram')}
            scope={L('all servers', 'semua server')}
            desc={L(
              'Send telemetry PNG chart, CPU/RAM summary, OCI MTD spend, SSL & RTT to Telegram.',
              'Kirim grafik PNG dan ringkasan CPU, RAM, biaya MTD, SSL, serta RTT ke Telegram.'
            )}
            icon={<Send className="h-4 w-4 text-cyan-400" />}
            busy={busyKey === 'digest'}
            onRun={() =>
              runOp('digest', 'telegram-digest', 'all-servers', async () => {
                await api.sendTelegramDigest()
                return L(
                  `Server digest sent to Telegram${botTag}.`,
                  `Laporan ringkasan server berhasil dikirim ke Telegram${botTag}.`
                )
              })
            }
          />
          <RunbookCard
            title={L('Daily Free-Tier Report', 'Laporan Harian Gratis')}
            scope={L('daily', 'harian')}
            desc={L(
              'Send today’s Always Free cost verification, A1 quotas, and budget guard status.',
              'Kirim laporan verifikasi biaya Always Free hari ini, kuota A1, dan status batas biaya email.'
            )}
            icon={<CalendarCheck className="h-4 w-4 text-sky-300" />}
            busy={busyKey === 'daily'}
            onRun={() =>
              runOp('daily', 'telegram-daily-report', 'fleet', async () => {
                await api.sendTelegramDigest('daily')
                return L(
                  `Daily free-tier report delivered to Telegram${botTag}.`,
                  `Laporan harian Always Free berhasil dikirim ke Telegram${botTag}.`
                )
              })
            }
          />
          <RunbookCard
            title={L('Test Telegram Bot', 'Uji Koneksi Bot Telegram')}
            scope="bot"
            desc={L(
              'Verify instant alert delivery path from Hub to your configured Telegram chat.',
              'Verifikasi pengiriman notifikasi peringatan instan dari server ke bot Telegram.'
            )}
            icon={<BellRing className="h-4 w-4 text-sky-400" />}
            busy={busyKey === 'test-tg'}
            onRun={() =>
              runOp('test-tg', 'test-telegram', botUsername ? `@${botUsername}` : 'telegram', async () => {
                await api.testTelegram()
                return L('Telegram test message delivered.', 'Pesan uji coba Telegram berhasil terkirim.')
              })
            }
          />
          <RunbookCard
            title={L('Sync All OCI Billing', 'Sinkronkan Tagihan OCI')}
            scope={`${nodes.length} ${L(nodes.length === 1 ? 'server' : 'servers', 'server')}`}
            desc={L(
              'Refresh OCI Usage API, Budgets & 7d Idle Guardrail across all connected nodes.',
              'Perbarui data tagihan, kuota Always Free, dan proteksi idle 7 hari di semua server.'
            )}
            icon={<RefreshCw className="h-4 w-4 text-sky-300" />}
            busy={busyKey === 'sync'}
            onRun={() =>
              runOp('sync', 'sync-all-finops', nodeNamesLabel, async () => {
                const res = await api.syncAllFinOps()
                return `${L('OCI sync completed:', 'Sinkronisasi OCI selesai:')} ${Object.entries(res.results)
                  .map(([k, v]) => `${k}=${v}`)
                  .join(' · ')}`
              })
            }
          />
          <RunbookCard
            title={L('Sweep Endpoints & SSL', 'Cek Endpoint & SSL')}
            scope="HTTPS/TLS"
            desc={L(
              'Immediately probe HTTPS TTFB latency and TLS certificate expiration across endpoints.',
              'Periksa latensi HTTPS dan sisa masa berlaku sertifikat TLS seluruh endpoint sekarang.'
            )}
            icon={<Globe className="h-4 w-4 text-sky-400" />}
            busy={busyKey === 'probes'}
            onRun={() =>
              runOp('probes', 'run-probes', 'endpoints', async () => {
                const res = await api.runProbes()
                const ok = (res.probes || []).filter((p) => p.latest?.ok).length
                return L(
                  `Sweep complete: ${ok}/${res.probes?.length ?? 0} endpoints healthy.`,
                  `Pemeriksaan selesai: ${ok}/${res.probes?.length ?? 0} endpoint normal.`
                )
              })
            }
          />
        </div>
      </section>

      {/* 2. Per-Node Maintenance */}
      <section className="space-y-3">
        <h2 className="text-xs font-semibold uppercase tracking-wider text-[var(--text-muted)] flex items-center gap-2">
          <Server className="h-3.5 w-3.5 text-sky-400" />
          {L('Per-Server Controls', 'Kontrol Per Server')}
        </h2>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-3.5">
          <div className="aurora-card-interactive rounded-2xl p-4 sm:p-5 flex flex-col justify-between gap-4">
            <div className="space-y-1.5">
              <div className="flex items-center gap-2 text-sm font-semibold text-[var(--text-primary)]">
                <Play className="h-4 w-4 text-sky-400" />
                <span>{L('Test & Reload Nginx', 'Uji & Muat Ulang Nginx')}</span>
              </div>
              <p className="text-xs text-[var(--text-muted)] leading-relaxed">
                {L('Validate configuration with', 'Validasi konfigurasi')}{' '}
                <span className="font-mono text-[var(--text-secondary)]">nginx -t</span>{' '}
                {L(
                  'then reload gracefully without dropping active connections.',
                  'lalu muat ulang web server tanpa memutus koneksi aktif.'
                )}
              </p>
            </div>
            <div className={`grid ${nodes.length > 1 ? 'grid-cols-2' : 'grid-cols-1'} gap-2`}>
              {nodes.map((n) => {
                const k = `nginx-${n.id}`
                const online = n.status === 'online'
                return (
                  <button
                    key={n.id}
                    disabled={busyKey === k || !online}
                    onClick={() =>
                      runOp(k, 'nginx-reload', n.id, async () => {
                        const res = await api.nginxReload(n.id)
                        return res.output || L('Nginx config valid and reloaded.', 'Konfigurasi nginx valid dan berhasil dimuat ulang.')
                      })
                    }
                    className="py-2 px-3 rounded-xl text-xs font-mono font-semibold aurora-elevated hover:border-cyan-500/45 text-[var(--text-primary)] disabled:opacity-50 inline-flex items-center justify-center gap-1.5 cursor-pointer"
                  >
                    <span className={`h-1.5 w-1.5 rounded-full ${online ? 'dot-live' : 'bg-rose-400'}`} />
                    {busyKey === k ? L('Working...', 'Memproses...') : n.id}
                  </button>
                )
              })}
            </div>
          </div>

          <div className="aurora-card-interactive rounded-2xl p-4 sm:p-5 flex flex-col justify-between gap-4">
            <div className="space-y-1.5">
              <div className="flex items-center gap-2 text-sm font-semibold text-[var(--text-primary)]">
                <Trash2 className="h-4 w-4 text-amber-400" />
                <span>{L('Vacuum System Logs (200 MB)', 'Bersihkan Log Sistem (200 MB)')}</span>
              </div>
              <p className="text-xs text-[var(--text-muted)] leading-relaxed">
                {L('Trim archived', 'Pangkas arsip log')}{' '}
                <span className="font-mono text-[var(--text-secondary)]">systemd-journald</span>{' '}
                {L(
                  'logs down to a safe 200 MB ceiling to keep boot storage clean.',
                  'lama hingga batas aman 200 MB agar ruang disk tetap lega.'
                )}
              </p>
            </div>
            <div className={`grid ${nodes.length > 1 ? 'grid-cols-2' : 'grid-cols-1'} gap-2`}>
              {nodes.map((n) => {
                const k = `vacuum-${n.id}`
                const online = n.status === 'online'
                return (
                  <button
                    key={n.id}
                    disabled={busyKey === k || !online}
                    onClick={() =>
                      runOp(k, 'journal-vacuum', n.id, async () => {
                        const res = await api.journalVacuum(n.id)
                        return res.output || L('Journal logs vacuumed to 200 MB.', 'Arsip log berhasil dibersihkan ke batas 200 MB.')
                      })
                    }
                    className="py-2 px-3 rounded-xl text-xs font-mono font-semibold aurora-elevated hover:border-amber-500/45 text-[var(--text-primary)] disabled:opacity-50 inline-flex items-center justify-center gap-1.5 cursor-pointer"
                  >
                    <span className={`h-1.5 w-1.5 rounded-full ${online ? 'dot-live' : 'bg-rose-400'}`} />
                    {busyKey === k ? L('Cleaning...', 'Membersihkan...') : n.id}
                  </button>
                )
              })}
            </div>
          </div>
        </div>
      </section>

      {/* 3. Live Operations Execution Console */}
      <section className="aurora-card rounded-2xl overflow-hidden">
        <div className="px-4 py-3 border-b border-[var(--border-subtle)] aurora-elevated flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 text-xs font-mono font-semibold text-[var(--text-primary)]">
            <Terminal className="h-4 w-4 text-cyan-400" />
            {L('Execution Output Console', 'Konsol Hasil Eksekusi')}
          </div>
          {consoleLog.length > 0 && (
            <button
              onClick={() => setConsoleLog([])}
              className="text-[11px] font-mono text-[var(--text-muted)] hover:text-[var(--text-primary)] cursor-pointer"
            >
              {L('Clear', 'Bersihkan')}
            </button>
          )}
        </div>

        <div className="bg-[#050710] font-mono text-xs p-4 min-h-[110px] max-h-64 overflow-y-auto space-y-2.5">
          {consoleLog.length === 0 ? (
            <div className="text-slate-500">
              ${' '}
              {L(
                'Ready to execute controls. Output streams here and is logged to the Audit Trail.',
                'Siap menjalankan perintah. Hasil eksekusi akan ditampilkan di sini dan otomatis dicatat pada Riwayat Audit.'
              )}
            </div>
          ) : (
            consoleLog.map((e) => (
              <div key={e.id} className="space-y-0.5 border-b border-slate-800/70 pb-2 last:border-b-0">
                <div className="flex flex-wrap items-center gap-2 text-[11px]">
                  <span className="text-slate-500">[{e.ts}]</span>
                  <span
                    className={`px-1.5 rounded font-bold ${
                      e.ok ? 'bg-sky-400/15 text-sky-300' : 'bg-rose-500/15 text-rose-400'
                    }`}
                  >
                    {e.ok ? 'OK' : 'ERR'}
                  </span>
                  <span className="text-cyan-400">{e.action}</span>
                  <span className="text-slate-500">→ {e.target}</span>
                </div>
                <div className={`whitespace-pre-wrap pl-1 ${e.ok ? 'text-slate-300' : 'text-rose-300'}`}>
                  {e.output}
                </div>
              </div>
            ))
          )}
        </div>
      </section>

      {/* 4. Core Platform Daemons */}
      <section className="aurora-card rounded-2xl p-5 space-y-3.5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h3 className="text-sm font-semibold text-[var(--text-primary)]">
            {L('Core Platform & Infrastructure Daemons', 'Layanan Inti Server')}
          </h3>
          <span className="text-xs font-mono text-[var(--text-muted)]">
            {fleetDaemons.length} {L('daemons monitored', 'layanan dipantau')}
          </span>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs font-mono">
            <thead>
              <tr className="border-b border-[var(--border-subtle)] text-[11px] text-[var(--text-muted)]">
                <th className="py-2 pr-3">Status</th>
                <th className="py-2 pr-3">Server</th>
                <th className="py-2 pr-3">{L('Unit', 'Layanan')}</th>
                <th className="py-2 pr-3 text-right">RAM</th>
                <th className="py-2 pr-3 text-right">{L('Uptime', 'Aktif')}</th>
                <th className="py-2 text-right">{L('Action', 'Aksi')}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--border-subtle)]">
              {fleetDaemons.map(({ nodeId, svc }) => {
                const up = svc.active_state === 'active'
                return (
                  <tr key={`${nodeId}-${svc.unit}`} className="hover-row">
                    <td className="py-2 pr-3">
                      {up ? (
                        <span className="inline-flex items-center gap-1.5 text-[var(--text-secondary)]">
                          <CheckCircle2 className="h-3.5 w-3.5 text-sky-400" /> {L('active', 'aktif')}
                        </span>
                      ) : (
                        <span className="inline-flex items-center gap-1 text-rose-400">
                          <XCircle className="h-3.5 w-3.5" /> {svc.active_state}
                        </span>
                      )}
                    </td>
                    <td className="py-2 pr-3 text-[var(--text-secondary)] whitespace-nowrap">{nodeId}</td>
                    <td className="py-2 pr-3 text-[var(--text-primary)] font-medium">{svc.unit}</td>
                    <td className="py-2 pr-3 text-right text-[var(--text-secondary)] whitespace-nowrap">
                      {svc.memory_bytes > 0 ? fmtBytes(svc.memory_bytes) : '—'}
                    </td>
                    <td className="py-2 pr-3 text-right text-[var(--text-muted)] whitespace-nowrap">
                      {fmtUptime(svc.uptime_sec)}
                    </td>
                    <td className="py-2 text-right">
                      <button
                        onClick={() => onOpenUnitLogs(nodeId, svc.unit)}
                        className="px-2 py-0.5 rounded-md aurora-elevated text-cyan-400 hover:text-cyan-300 cursor-pointer"
                      >
                        {L('Logs →', 'Log →')}
                      </button>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  )
}

const RunbookCard: React.FC<{
  title: string
  scope: string
  desc: string
  icon: React.ReactNode
  busy: boolean
  onRun: () => void
}> = ({ title, scope, desc, icon, busy, onRun }) => {
  const { L } = useI18n()
  return (
    <div className="aurora-card-interactive rounded-2xl p-4 flex flex-col justify-between gap-4">
      <div className="space-y-2.5">
        <div className="flex items-center justify-between gap-2">
          <div className="h-8 w-8 rounded-lg aurora-elevated flex items-center justify-center shrink-0">
            {icon}
          </div>
          <span className="px-2 py-0.5 rounded-md text-[10px] font-mono aurora-elevated text-[var(--text-muted)] whitespace-nowrap shrink-0">
            {scope}
          </span>
        </div>
        <div className="space-y-1">
          <h3 className="text-[13.5px] font-semibold text-[var(--text-primary)] leading-snug">
            {title}
          </h3>
          <p className="text-xs text-[var(--text-muted)] leading-relaxed">{desc}</p>
        </div>
      </div>
      <button
        onClick={onRun}
        disabled={busy}
        className="w-full py-2 px-3 rounded-xl text-xs font-mono font-semibold aurora-elevated hover:border-sky-400/40 text-[var(--text-primary)] disabled:opacity-50 cursor-pointer transition-colors"
      >
        {busy ? L('Running...', 'Menjalankan...') : L('Run →', 'Jalankan →')}
      </button>
    </div>
  )
}
