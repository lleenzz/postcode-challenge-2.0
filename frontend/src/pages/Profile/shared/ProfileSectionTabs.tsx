import type { ReactNode } from 'react'
import { useNavigate } from 'react-router-dom'
import './ProfileSectionTabs.scss'

export interface ProfileTabItem {
  id: string
  label: string
  to: string
  icon?: ReactNode
  isActive: boolean
}

interface ProfileSectionTabsProps {
  ariaLabel: string
  tabs: ProfileTabItem[]
}

export default function ProfileSectionTabs({ ariaLabel, tabs }: ProfileSectionTabsProps) {
  const navigate = useNavigate()

  return (
    <div className="profile-section-tabs" role="tablist" aria-label={ariaLabel}>
      {tabs.map((tab) => (
        <button
          key={tab.id}
          type="button"
          role="tab"
          aria-selected={tab.isActive}
          className={`profile-section-tabs__tab${tab.isActive ? ' is-active' : ''}`}
          onClick={() => navigate(tab.to)}
        >
          {tab.icon}
          <span>{tab.label}</span>
        </button>
      ))}
    </div>
  )
}
