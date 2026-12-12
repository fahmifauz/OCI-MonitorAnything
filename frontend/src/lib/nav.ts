import type { NavTab } from '../types'
import type { Lang } from './i18n'

export type NavGroupId = 'observe' | 'infrastructure' | 'finops' | 'operations'

export interface NavItemDef {
  id: NavTab
  group: NavGroupId
  groupLabel: string
  label: string
  shortLabel: string
  subtitle: string
}

export interface NavGroupDef {
  id: NavGroupId
  label: string
  items: NavItemDef[]
}

export function getNavGroups(lang: Lang): NavGroupDef[] {
  const L = (en: string, id: string) => (lang === 'id' ? id : en)
  return [
    {
      id: 'observe',
      label: L('OBSERVE', 'PEMANTAUAN'),
      items: [
        {
          id: 'pulse',
          group: 'observe',
          groupLabel: L('Observe', 'Pemantauan'),
          label: L('Overview', 'Ringkasan'),
          shortLabel: L('Overview', 'Ringkasan'),
          subtitle: L(
            'Fleet health score, server status, and recent activity',
            'Skor kesehatan armada, status server, dan aktivitas terkini'
          ),
        },
        {
          id: 'endpoints',
          group: 'observe',
          groupLabel: L('Observe', 'Pemantauan'),
          label: L('Endpoints & SSL', 'Endpoint & SSL'),
          shortLabel: L('Endpoints', 'Endpoint'),
          subtitle: L(
            'HTTPS endpoint latency (TTFB), uptime history, and TLS certificate expiry',
            'Latensi endpoint HTTPS (TTFB), ketersediaan 24 jam, dan masa berlaku sertifikat TLS'
          ),
        },
        {
          id: 'network',
          group: 'observe',
          groupLabel: L('Observe', 'Pemantauan'),
          label: L('Network & Mesh', 'Jaringan & Koneksi'),
          shortLabel: L('Network', 'Jaringan'),
          subtitle: L(
            'Cross-region & edge RTT latency, VNIC traffic, and listening ports',
            'Latensi koneksi antar wilayah & edge, trafik VNIC, dan daftar port terbuka'
          ),
        },
      ],
    },
    {
      id: 'infrastructure',
      label: L('INFRASTRUCTURE', 'INFRASTRUKTUR'),
      items: [
        {
          id: 'compute',
          group: 'infrastructure',
          groupLabel: L('Infrastructure', 'Infrastruktur'),
          label: L('Compute & Processes', 'Komputasi & Proses'),
          shortLabel: L('Compute', 'Komputasi'),
          subtitle: L(
            'CPU & memory telemetry, per-core load, and active processes',
            'Telemetri CPU & memori, beban per-core, dan daftar proses aktif'
          ),
        },
        {
          id: 'services',
          group: 'infrastructure',
          groupLabel: L('Infrastructure', 'Infrastruktur'),
          label: L('Services & Logs', 'Layanan & Log'),
          shortLabel: L('Services', 'Layanan'),
          subtitle: L(
            'Systemd service management and live journalctl log inspection',
            'Pengelolaan layanan systemd dan pemantauan log journalctl secara langsung'
          ),
        },
        {
          id: 'storage',
          group: 'infrastructure',
          groupLabel: L('Infrastructure', 'Infrastruktur'),
          label: L('Storage & Disk', 'Penyimpanan & Disk'),
          shortLabel: L('Storage', 'Disk'),
          subtitle: L(
            'Boot volume capacity, Disk I/O throughput, and directory breakdown',
            'Kapasitas volume boot, kecepatan I/O disk, dan rincian penggunaan direktori'
          ),
        },
      ],
    },
    {
      id: 'finops',
      label: L('BILLING & QUOTAS', 'BIAYA & KUOTA'),
      items: [
        {
          id: 'finops',
          group: 'finops',
          groupLabel: L('Billing & Quotas', 'Biaya & Kuota'),
          label: L('FinOps & Always Free', 'Tagihan & Always Free'),
          shortLabel: L('FinOps', 'Tagihan'),
          subtitle: L(
            '30-day OCI billing history, monthly free quotas, 7d idle protection, and email budget guards',
            'Riwayat tagihan OCI 30 hari, kuota bulanan, proteksi idle 7 hari, dan pengaman biaya email'
          ),
        },
      ],
    },
    {
      id: 'operations',
      label: L('OPERATIONS', 'OPERASIONAL'),
      items: [
        {
          id: 'runbooks',
          group: 'operations',
          groupLabel: L('Operations', 'Operasional'),
          label: L('Actions & Maintenance', 'Aksi & Perawatan'),
          shortLabel: L('Actions', 'Perawatan'),
          subtitle: L(
            'One-click server maintenance, live execution console, and core daemon status',
            'Eksekusi perawatan server satu klik, konsol hasil, dan status daemon utama'
          ),
        },
        {
          id: 'security',
          group: 'operations',
          groupLabel: L('Operations', 'Operasional'),
          label: L('Security & Audit', 'Keamanan & Audit'),
          shortLabel: L('Security', 'Keamanan'),
          subtitle: L(
            'Automated alerting rules, SSH & Fail2ban posture, and operator audit log',
            'Aturan peringatan otomatis, keamanan SSH & Fail2ban, serta riwayat audit operator'
          ),
        },
      ],
    },
  ]
}

export function getNavMeta(tab: NavTab, lang: Lang): NavItemDef {
  const all = getNavGroups(lang).flatMap((g) => g.items)
  return all.find((i) => i.id === tab) ?? all[0]
}
