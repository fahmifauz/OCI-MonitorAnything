import React, { useId } from 'react'

export const BrandMark: React.FC<{
  size?: number
  className?: string
}> = ({ size = 28, className = '' }) => {
  const uid = useId().replace(/:/g, '')
  const bgId = `zt-bg-${uid}`
  const ringId = `zt-ring-${uid}`
  const maskId = `zt-mask-${uid}`

  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 64 64"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={`shrink-0 ${className}`}
      aria-hidden="true"
    >
      <defs>
        <radialGradient id={bgId} cx="30%" cy="20%" r="85%">
          <stop offset="0%" stopColor="#181C26" />
          <stop offset="100%" stopColor="#080A0F" />
        </radialGradient>
        <linearGradient id={ringId} x1="12" y1="52" x2="52" y2="12" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#FFFFFF" />
          <stop offset="68%" stopColor="#CBD5E1" />
          <stop offset="100%" stopColor="#F8FAFC" stopOpacity="0.28" />
        </linearGradient>
        <mask id={maskId}>
          <rect width="64" height="64" fill="white" />
          <circle cx="34.2" cy="29.8" r="13.8" fill="black" />
          <circle cx="44.2" cy="19.8" r="6.8" fill="black" />
        </mask>
      </defs>
      <rect
        x="1"
        y="1"
        width="62"
        height="62"
        rx="15"
        fill={`url(#${bgId})`}
        stroke="#FFFFFF"
        strokeOpacity="0.16"
        strokeWidth="1.5"
      />
      <circle cx="31.2" cy="32.8" r="19.5" fill={`url(#${ringId})`} mask={`url(#${maskId})`} />
      <circle cx="44.2" cy="19.8" r="3.7" fill="#38BDF8" />
    </svg>
  )
}
