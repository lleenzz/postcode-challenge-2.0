import React from 'react';
import './Tabs.scss';

export interface TabItem {
    id: string;
    label: string;
}

interface TabsProps {
    items: TabItem[];
    activeTab: string;
    onChange: (id: string) => void;
    className?: string;
}

export const Tabs: React.FC<TabsProps> = ({
                                              items,
                                              activeTab,
                                              onChange,
                                              className = '',
                                          }) => {
    return (
        <div className={`tabs-container ${className}`}>
            <div className="tabs-list">
                {items.map((tab) => {
                    const isActive = tab.id === activeTab;
                    return (
                        <button
                            key={tab.id}
                            type="button"
                            className={`tab-button ${isActive ? 'is-active' : ''}`}
                            onClick={() => onChange(tab.id)}
                        >
                            <h4 className="tab-label">{tab.label}</h4>
                            {isActive && <div className="tab-active-line" />}
                        </button>
                    );
                })}
            </div>
            <div className="tabs-bottom-line" />
        </div>
    );
};