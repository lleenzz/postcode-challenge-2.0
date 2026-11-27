import React from "react";
import { Check } from "lucide-react";
import "./Checkbox.scss";

export interface CheckboxProps
    extends Omit<React.InputHTMLAttributes<HTMLInputElement>, "type"> {
    label?: React.ReactNode;
    className?: string;
    error?: boolean;
}

export const Checkbox: React.FC<CheckboxProps> = ({
                                                      label = "Unchecked",
                                                      className = "",
                                                      error = false,
                                                      ...props
                                                  }) => {
    return (
        <label className={`custom-checkbox-wrapper ${error ? 'is-error' : ''} ${className}`}>
            <input type="checkbox" className="checkbox-native" {...props} />
            <span className="checkbox-custom" aria-hidden="true">
                <span className="checkbox-icon">
                    <Check size={14} strokeWidth={2.75} aria-hidden="true" />
                </span>
            </span>
            {label && <span className="checkbox-label">{label}</span>}
        </label>
    );
};

export default Checkbox;