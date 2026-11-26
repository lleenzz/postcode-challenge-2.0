import { useRef, useCallback, useEffect, useState } from 'react'
import { ShieldCheck, Zap, Tag } from 'lucide-react'
import './PremiumParcel3D.scss'

interface PremiumParcel3DProps {
  compact?: boolean
  className?: string
}

export default function PremiumParcel3D({ compact = false, className = '' }: PremiumParcel3DProps) {
  const wrapRef = useRef<HTMLDivElement>(null)
  const [tilt, setTilt] = useState({ x: 0, y: 0, shine: 50 })
  const rafRef = useRef(0)

  const handleMove = useCallback((clientX: number, clientY: number) => {
    const el = wrapRef.current
    if (!el) return
    const rect = el.getBoundingClientRect()
    const cx = rect.left + rect.width / 2
    const cy = rect.top + rect.height / 2
    const dx = (clientX - cx) / (rect.width / 2)
    const dy = (clientY - cy) / (rect.height / 2)
    cancelAnimationFrame(rafRef.current)
    rafRef.current = requestAnimationFrame(() => {
      setTilt({ x: dy * -8, y: dx * 12, shine: 50 + dx * 30 })
    })
  }, [])

  const handleMouse = useCallback(
    (e: React.MouseEvent) => handleMove(e.clientX, e.clientY),
    [handleMove],
  )

  const handleLeave = useCallback(() => {
    cancelAnimationFrame(rafRef.current)
    setTilt({ x: 0, y: 0, shine: 50 })
  }, [])

  useEffect(() => () => cancelAnimationFrame(rafRef.current), [])

  const rootClass = [
    'parcel3d',
    compact ? 'parcel3d--compact' : '',
    className,
  ]
    .filter(Boolean)
    .join(' ')

  return (
    <div
      ref={wrapRef}
      className={rootClass}
      onMouseMove={handleMouse}
      onMouseLeave={handleLeave}
      aria-hidden="true"
    >
      <div
        className="parcel3d__box"
        style={{
          transform: `perspective(800px) rotateX(${tilt.x}deg) rotateY(${tilt.y}deg)`,
        }}
      >
        {/* Shine overlay */}
        <div
          className="parcel3d__shine"
          style={{
            background: `radial-gradient(circle at ${tilt.shine}% 40%, rgba(255,255,255,0.18) 0%, transparent 70%)`,
          }}
        />

        {/* Top face (lid) */}
        <div className="parcel3d__top" />

        {/* Front face */}
        <div className="parcel3d__front">
          {/* Blue ribbon */}
          <div className="parcel3d__ribbon" />
          <div className="parcel3d__ribbon parcel3d__ribbon--v" />

          {/* Label */}
          <div className="parcel3d__label">
            <span className="parcel3d__label-brand">ПОЧТА</span>
            <span className="parcel3d__label-sep">|</span>
            <span className="parcel3d__label-prem">ПРЕМИУМ</span>
          </div>

          {/* Blue seal */}
          <div className="parcel3d__seal" />
        </div>

        {/* Right face */}
        <div className="parcel3d__right" />
      </div>

      {/* Floating micro-badges */}
      <div className="parcel3d__badges">
        <span className="parcel3d__badge parcel3d__badge--fast">
          <Zap size={12} />
          <span>Fast-Track</span>
        </span>
        <span className="parcel3d__badge parcel3d__badge--discount">
          <Tag size={12} />
          <span>−20%</span>
        </span>
        <span className="parcel3d__badge parcel3d__badge--shield">
          <ShieldCheck size={12} />
        </span>
      </div>
    </div>
  )
}
