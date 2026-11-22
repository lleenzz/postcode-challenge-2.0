import React from "react";

export const EditProfileIcon: React.FC<React.SVGProps<SVGSVGElement>> = (props) => {
    return (
        <svg
            width="19"
            height="19"
            viewBox="0 0 19 19"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
            {...props}
        >
            <path
                d="M9 1.76776H3C1.89543 1.76776 1 2.66319 1 3.76776V15.7678C1 16.8723 1.89543 17.7678 3 17.7678H15C16.1046 17.7678 17 16.8723 17 15.7678V9.76776M6 12.7678V10.2678L14.75 1.51776C15.4404 0.827404 16.5596 0.827405 17.25 1.51776C17.9404 2.20812 17.9404 3.32741 17.25 4.01776L12.5 8.76776L8.5 12.7678H6Z"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
};