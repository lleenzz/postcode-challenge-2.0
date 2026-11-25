import type { ReactNode } from 'react'
import './CabinetSection.scss'

interface CabinetSectionProps {
  title: string
  description: string
  children?: ReactNode
}

export default function CabinetSection({ title, description, children }: CabinetSectionProps) {
  return (
    <div className="cabinet-section">
      <h1>{title}</h1>
      <p className="cabinet-section__description">{description}</p>
      {children ?? <div className="cabinet-section__notice" role="status">Раздел подготовлен для следующего этапа разработки. Данные и действия появятся после реализации соответствующего API.</div>}
    </div>
  )
}
