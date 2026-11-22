import React from "react";

export const SuccessIcon: React.FC<React.SVGProps<SVGSVGElement>> = (props) => {
    return (
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg" {...props}>
            <g clipPath="url(#clip0_2503_1455)">
                <path d="M24 0H0V24H24V0Z" fill="white" fillOpacity="0.01"/>
                <path d="M12.0028 2L14.6294 3.91602L17.8806 3.90983L18.8794 7.00385L21.5133 8.90985L20.5028 12L21.5133 15.0901L18.8794 16.9961L17.8806 20.0902L14.6294 20.084L12.0028 22L9.3761 20.084L6.1249 20.0902L5.1261 16.9961L2.49219 15.0901L3.50275 12L2.49219 8.90985L5.1261 7.00385L6.1249 3.90983L9.3761 3.91602L12.0028 2Z" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
                <path d="M8.5 12L11 14.5L16 9.5" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
            </g>
            <defs>
                <clipPath id="clip0_2503_1455">
                    <rect width="24" height="24" fill="white"/>
                </clipPath>
            </defs>
        </svg>
    );
};