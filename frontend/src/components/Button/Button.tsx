import React from 'react';
import './Button.scss';

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
    text: string;
    icon?: React.ReactNode;
    variant?: 'btn-blue' | 'btn-black' | 'btn-outline' | 'btn-secondary' | 'btn-danger-outline';
    size?: 'lg' | 'sm';
    loading?: boolean;
}

const Button: React.FC<ButtonProps> = ({ text, icon, variant = 'btn-blue', size = 'lg', loading = false, disabled, className = '', ...props }) => {
    return (
        <button className={`btn ${variant} ${size} ${loading ? 'is-loading' : ''} ${className}`.trim()} disabled={disabled || loading} aria-busy={loading || undefined} {...props}>
            {icon && !loading && <span className="btn-icon">{icon}</span>}
            {text}
        </button>
    );
};

export default Button;
