import { getActiveLang } from './i18n'

export function fmtBytes(bytes: number | undefined | null, decimals = 1): string {
  if (!bytes || bytes <= 0) return '0 B'
  const k = 1024
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB']
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(k)), units.length - 1)
  return `${(bytes / Math.pow(k, i)).toFixed(i === 0 ? 0 : decimals)} ${units[i]}`
}

export function fmtBitrate(bytesPerSec: number | undefined | null): string {
  if (!bytesPerSec || bytesPerSec <= 0) return '0 Kbps'
  const bps = bytesPerSec * 8
  if (bps < 1000) return `${bps.toFixed(0)} bps`
  if (bps < 1_000_000) return `${(bps / 1000).toFixed(1)} Kbps`
  if (bps < 1_000_000_000) return `${(bps / 1_000_000).toFixed(2)} Mbps`
  return `${(bps / 1_000_000_000).toFixed(2)} Gbps`
}

export function fmtDiskRate(bytesPerSec: number | undefined | null): string {
  if (!bytesPerSec || bytesPerSec <= 0) return '0 B/s'
  if (bytesPerSec < 1024) return `${bytesPerSec.toFixed(0)} B/s`
  if (bytesPerSec < 1024 * 1024) return `${(bytesPerSec / 1024).toFixed(1)} KB/s`
  return `${(bytesPerSec / (1024 * 1024)).toFixed(2)} MB/s`
}

export function fmtUptime(sec: number | undefined | null): string {
  if (!sec || sec <= 0) return '—'
  const d = Math.floor(sec / 86400)
  const h = Math.floor((sec % 86400) / 3600)
  const m = Math.floor((sec % 3600) / 60)
  if (getActiveLang() === 'id') {
    if (d > 0) return `${d}h ${h}j`
    if (h > 0) return `${h}j ${m}m`
    return `${m}m`
  }
  if (d > 0) return `${d}d ${h}h`
  if (h > 0) return `${h}h ${m}m`
  return `${m}m`
}

export function fmtTime(unixSec: number | undefined | null): string {
  if (!unixSec) return '—'
  const d = new Date(unixSec * 1000)
  const loc = getActiveLang() === 'id' ? 'id-ID' : 'en-US'
  return d.toLocaleTimeString(loc, { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false })
}

export function fmtDateTime(unixSec: number | undefined | null): string {
  if (!unixSec) return '—'
  const d = new Date(unixSec * 1000)
  const loc = getActiveLang() === 'id' ? 'id-ID' : 'en-US'
  return d.toLocaleString(loc, {
    month: 'short',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  })
}

export function fmtRelative(unixSec: number | undefined | null): string {
  const isID = getActiveLang() === 'id'
  if (!unixSec) return isID ? 'belum pernah' : 'never'
  const diff = Math.max(0, Math.floor(Date.now() / 1000) - unixSec)
  if (diff < 5) return isID ? 'baru saja' : 'just now'
  if (diff < 60) return isID ? `${diff} dtk lalu` : `${diff}s ago`
  if (diff < 3600) return isID ? `${Math.floor(diff / 60)} mnt lalu` : `${Math.floor(diff / 60)}m ago`
  if (diff < 86400) return isID ? `${Math.floor(diff / 3600)} jam lalu` : `${Math.floor(diff / 3600)}h ago`
  return isID ? `${Math.floor(diff / 86400)} hari lalu` : `${Math.floor(diff / 86400)}d ago`
}

export function fmtMoney(val: number | undefined | null, currency = 'USD'): string {
  const n = val ?? 0
  return `${currency} ${n.toFixed(2)}`
}

export function regionBadge(region: string): { code: string; label: string } {
  const r = (region || '').trim()
  if (!r) return { code: 'OCI', label: getActiveLang() === 'id' ? 'tidak diketahui' : 'unknown' }
  const prefix = r.split('-')[0]?.toUpperCase() || 'OCI'
  return { code: prefix.slice(0, 3), label: r }
}

export function calcFleetSpecs(
  nodes: { cpu_cores?: number; ram_total_bytes?: number; disk_total_bytes?: number; finops?: { storage_used_gb?: number } }[]
): { cores: number; ramGB: number; storageGB: number } {
  const cores = nodes.reduce((a, n) => a + (n.cpu_cores || 0), 0)
  const ramGB = Math.round(nodes.reduce((a, n) => a + (n.ram_total_bytes || 0), 0) / 1073741824)
  const storageGB = Math.round(
    nodes.reduce((a, n) => a + (n.finops?.storage_used_gb || Math.round((n.disk_total_bytes || 0) / 1073741824) || 0), 0)
  )
  return { cores, ramGB, storageGB }
}
