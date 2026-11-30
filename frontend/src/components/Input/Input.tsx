import React, { useId, useState } from "react";
import { IMaskInput } from "react-imask";
import { EyeIcon } from "../../assets/icons/EyeIcon";
import { EyeOffIcon } from "../../assets/icons/EyeOffIcon";
import "./Input.scss";

export interface InputProps
    extends React.InputHTMLAttributes<HTMLInputElement> {
    label?: string;
    leftIcon?: React.ReactNode;
    rightIcon?: React.ReactNode;
    error?: string | boolean;
    variant?: "outline" | "line" | "filled";
    inputSize?: "lg" | "md" | "sm";
    className?: string;
}

const Input: React.FC<InputProps> = ({
                                         label,
                                         leftIcon,
                                         rightIcon,
                                         error,
                                         variant = "outline",
                                         inputSize = "lg",
                                         className = "",
                                         type,
                                         value,
                                         onChange,
                                         onFocus,
                                         onBlur,
                                         onWheel,
                                         disabled,
                                         autoComplete,
                                         id,
                                         ...props
                                     }) => {
    const generatedId = useId();
    const inputId = id ?? generatedId;
    const [isFocused, setIsFocused] = useState(false);
    const [showPassword, setShowPassword] = useState(false);

    const handleFocus = (e: React.FocusEvent<HTMLInputElement>) => {
        if (disabled) return;
        setIsFocused(true);
        onFocus?.(e);
    };

    const handleBlur = (e: React.FocusEvent<HTMLInputElement>) => {
        setIsFocused(false);
        onBlur?.(e);
    };

    const isPasswordType = type === "password";

    const currentInputType = isPasswordType
        ? showPassword
            ? "text"
            : "password"
        : type;

    const commonClassName = "text-input";

    return (
        <div className={`input-container ${className}`}>
            {label && (
                <label className="input-label" htmlFor={inputId}>
                    {label}
                </label>
            )}

            <div
                className={`custom-input-wrapper variant-${variant} size-${inputSize} ${
                    error ? "is-error" : ""
                } ${isFocused && !disabled ? "is-focused" : ""}`}
            >
                {leftIcon && (
                    <div className="input-icon">
                        {leftIcon}
                    </div>
                )}

                {type === "tel" ? (
                    <IMaskInput
                        {...props}
                        id={inputId}
                        disabled={disabled}
                        autoComplete={autoComplete ?? "tel"}
                        className={`${commonClassName}${!isFocused && String(value || "").replace(/\D/g, "").length <= 1 ? " phone-placeholder" : ""}`}
                        mask="+{7} (000) 000-00-00"
                        value={value ? String(value) : ""}
                        unmask={false}
                        lazy={false}
                        placeholderChar="_"
                        type="tel"
                        onAccept={(maskedValue) => {
                            if (disabled) return;
                            const syntheticEvent = {
                                target: {
                                    value: maskedValue,
                                },
                            } as React.ChangeEvent<HTMLInputElement>;

                            onChange?.(syntheticEvent);
                        }}
                        onFocus={handleFocus}
                        onBlur={handleBlur}
                    />
                ) : (
                    <input
                        {...props}
                        id={inputId}
                        disabled={disabled}
                        className={commonClassName}
                        type={currentInputType}
                        value={value}
                        onFocus={handleFocus}
                        onBlur={handleBlur}
                        onWheel={(e) => {
                            if (type === "number") {
                                e.currentTarget.blur();
                            }
                            onWheel?.(e);
                        }}
                        onChange={onChange}
                        autoComplete={autoComplete ?? (isPasswordType ? "new-password" : "off")}
                    />
                )}

                {isPasswordType ? (
                    <button
                        type="button"
                        disabled={disabled}
                        className="input-icon password-toggle-btn"
                        onClick={() => setShowPassword(!showPassword)}
                        aria-label={showPassword ? "Скрыть пароль" : "Показать пароль"}
                        aria-pressed={showPassword}
                    >
                        {showPassword ? <EyeIcon /> : <EyeOffIcon />}
                    </button>
                ) : (
                    rightIcon && (
                        <div className="input-icon">
                            {rightIcon}
                        </div>
                    )
                )}
            </div>

            {typeof error === "string" && (
                <span className="input-error-text">
                    {error}
                </span>
            )}
        </div>
    );
};

export default Input;
