import React from "react";
import { CheckIcon } from "../../assets/icons/CheckIcon";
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
            <span className="checkbox-custom">
                <span className="checkbox-icon">
                    <CheckIcon />
                </span>
            </span>
            {label && <span className="checkbox-label">{label}</span>}
        </label>
    );
};

export default Checkbox;