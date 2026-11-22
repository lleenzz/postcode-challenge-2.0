import React from 'react';
import './Button.scss';

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
    text: string;
    icon?: React.ReactNode;
    variant?: string;
    size?: 'lg' | 'sm';
}

const Button: React.FC<ButtonProps> = ({ text, icon, variant = '', size = 'lg', ...props }) => {
    return (
        <button className={`btn ${variant} ${size}`} {...props}>
            {icon && <span className="btn-icon">{icon}</span>}
            {text}
        </button>
    );
};

export default Button;