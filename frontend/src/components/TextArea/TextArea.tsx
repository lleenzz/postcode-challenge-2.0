import React from 'react';
import './TextArea.scss';

export interface TextAreaProps extends React.TextareaHTMLAttributes<HTMLTextAreaElement> {
    className?: string;
}

export const TextArea: React.FC<TextAreaProps> = ({ className = '', ...props }) => {
    return (
        <textarea
            className={`text-area ${className}`}
            {...props}
        />
    );
};

export default TextArea;