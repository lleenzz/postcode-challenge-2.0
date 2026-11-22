import React from 'react';
import './Toggle.scss';

interface ToggleProps {
    checked: boolean;
    onChange: (checked: boolean) => void;
    id?: string;
}

export const Toggle: React.FC<ToggleProps> = ({
                                                  checked,
                                                  onChange,
                                                  id,
                                              }) => {
    return (
        <label className="toggle-switch">
            <input
                id={id}
                type="checkbox"
                checked={checked}
                onChange={(e) => onChange(e.target.checked)}
            />
            <span className="toggle-slider" />
        </label>
    );
};

export default Toggle;