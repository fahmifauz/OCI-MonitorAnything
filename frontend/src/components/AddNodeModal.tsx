import React, { useEffect, useState } from 'react'
import { Check, Copy, PlusCircle, Server, Terminal, X } from 'lucide-react'
import { api } from '../lib/api'
import { useI18n } from '../lib/i18n'

interface AddNodeModalProps {
  open: boolean
  onClose: () => void
}

export const AddNodeModal: React.FC<AddNodeModalProps> = ({ open, onClose }) => {
  const { L } = useI18n()
  const [nodeId, setNodeId] = useState('oci-node-2')
  const [baseCmd, setBaseCmd] = useState('')
  const [hubWs, setHubWs] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    if (!open) return
    setLoading(true)
    setError('')
    api
      .agentCommand()
      .then((res) => {
        setBaseCmd(res.command)
        setHubWs(res.hub_ws_url)
      })
      .catch((err) => setError(err instanceof Error ? err.message : 'Failed to load command'))
      .finally(() => setLoading(false))
  }, [open])

  if (!open) return null

  const safeId = (nodeId.trim() || 'oci-node-2').replace(/[^a-zA-Z0-9._-]/g, '-')
  const finalCmd = baseCmd.replace(/--node-id\s+\S+/, `--node-id ${safeId}`)

  const copyCmd = async () => {
    if (!finalCmd) return
    try {
      await navigator.clipboard.writeText(finalCmd)
      setCopied(true)
      setTimeout(() => setCopied(false), 1800)
    } catch {
      // ignore clipboard errors
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/70 backdrop-blur-sm"
      onClick={onClose}
    >
      <div
        className="aurora-overlay rounded-2xl w-full max-w-xl p-5 sm:p-6 space-y-4"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-start justify-between gap-3">
          <div className="flex items-center gap-2.5">
            <div className="h-9 w-9 rounded-xl aurora-elevated flex items-center justify-center text-cyan-400">
              <PlusCircle className="h-5 w-5" />
            </div>
            <div>
              <h3 className="text-sm font-bold text-[var(--text-primary)]">
                {L('Add Another OCI Server', 'Tambah Server OCI Baru')}
              </h3>
              <p className="text-xs text-[var(--text-muted)]">
                {L(
                  'Connect a 2nd, 3rd, or Nth Oracle Cloud VPS to this Hub in 10 seconds.',
                  'Hubungkan VPS Oracle Cloud ke-2, ke-3, atau ke-N ke Hub ini dalam 10 detik.'
                )}
              </p>
            </div>
          </div>
          <button
            onClick={onClose}
            className="p-1.5 rounded-lg aurora-elevated text-[var(--text-muted)] hover:text-[var(--text-primary)] cursor-pointer"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="space-y-2">
          <label className="text-xs font-medium text-[var(--text-secondary)] flex items-center gap-1.5">
            <Server className="h-3.5 w-3.5 text-cyan-400" />
            {L('Server Name (Node ID)', 'Nama Server (Node ID)')}
          </label>
          <input
            value={nodeId}
            onChange={(e) => setNodeId(e.target.value)}
            placeholder="oci-singapore"
            className="w-full px-3.5 py-2 rounded-xl text-xs font-mono aurora-elevated text-[var(--text-primary)] focus:outline-none focus:border-cyan-500"
          />
        </div>

        <div className="space-y-2">
          <div className="flex items-center justify-between">
            <span className="text-xs font-medium text-[var(--text-secondary)] inline-flex items-center gap-1.5">
              <Terminal className="h-3.5 w-3.5 text-violet-400" />
              {L('Run on the new server (SSH as root)', 'Jalankan di server baru (SSH sebagai root)')}
            </span>
            <button
              onClick={copyCmd}
              disabled={!finalCmd}
              className="px-2.5 py-1 rounded-lg text-[11px] font-mono aurora-btn-primary inline-flex items-center gap-1 cursor-pointer disabled:opacity-50"
            >
              {copied ? <Check className="h-3 w-3" /> : <Copy className="h-3 w-3" />}
              {copied ? L('Copied!', 'Tersalin!') : L('Copy Command', 'Salin Perintah')}
            </button>
          </div>

          <div className="aurora-elevated rounded-xl p-3.5 font-mono text-[11px] leading-relaxed text-cyan-300 break-all select-all">
            {loading
              ? L('Generating agent install command...', 'Menyiapkan perintah instalasi agen...')
              : error
              ? error
              : finalCmd}
          </div>
        </div>

        <div className="text-[11px] text-[var(--text-muted)] space-y-1 pt-2 border-t border-[var(--border-subtle)]">
          <p>
            • {L('Hub WebSocket endpoint:', 'Endpoint WebSocket Hub:')}{' '}
            <code className="text-[var(--text-secondary)]">{hubWs || '—'}</code>
          </p>
          <p>
            •{' '}
            {L(
              'Once started, the new server automatically appears across Overview, Compute, Storage, Network, FinOps, and Telegram Bot.',
              'Setelah berjalan, server baru otomatis muncul di Ringkasan, Komputasi, Penyimpanan, Jaringan, Tagihan, dan Bot Telegram.'
            )}
          </p>
        </div>
      </div>
    </div>
  )
}
