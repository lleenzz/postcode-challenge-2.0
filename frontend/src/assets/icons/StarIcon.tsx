import React, { useState, useEffect } from "react";

interface StarIconProps extends React.HTMLAttributes<HTMLSpanElement> {
    fillValue?: number;
}

export const StarIcon: React.FC<StarIconProps> = ({ fillValue = 0, style, ...props }) => {
    const starPath = "M11.7158 2.67383C11.8146 2.47459 12.085 2.44315 12.2305 2.59766L12.2852 2.67578L14.9688 8.10352L15.2021 8.57422L15.7217 8.64941L21.7295 9.52344H21.7305C21.9571 9.55645 22.0608 9.80298 21.96 9.9834L21.9043 10.0557L17.5576 14.2803L17.1797 14.6475L17.2695 15.167L18.2969 21.1338C18.3329 21.3459 18.1375 21.5324 17.9287 21.4922L17.8389 21.4609L12.4639 18.6436L12 18.3994L11.5361 18.6436L6.16113 21.4609L6.1582 21.4619C5.92737 21.584 5.66093 21.3822 5.70312 21.1338L6.73047 15.167L6.82031 14.6475L6.44238 14.2803L2.0957 10.0557C1.91221 9.87749 2.01074 9.56114 2.26953 9.52344H2.27051L8.27832 8.64941L8.79785 8.57422L9.03125 8.10352L11.7158 2.67383Z";

    const [isMobile, setIsMobile] = useState(false);

    useEffect(() => {
        const checkMobile = () => {
            setIsMobile(window.innerWidth <= 600);
        };

        checkMobile();
        window.addEventListener("resize", checkMobile);
        return () => window.removeEventListener("resize", checkMobile);
    }, []);

    const size = isMobile ? 16 : 24;


    let widthPercentage = 0;
    if (fillValue > 0) {
        const startX = 3.5;
        const endX = 20.5;
        const currentX = startX + (endX - startX) * fillValue;
        widthPercentage = (currentX / 24) * 100;
    }

    return (
        <span
            {...props}
            style={{
                position: 'relative',
                display: 'inline-block',
                width: `${size}px`,
                height: `${size}px`,
                flexShrink: 0,
                ...style
            }}
        >

            <svg
                width="100%"
                height="100%"
                viewBox="0 0 24 24"
                fill="none"
                xmlns="http://www.w3.org/2000/svg"
                style={{ position: 'absolute', inset: 0, display: 'block' }}
            >
                <path d={starPath} fill="#FFF" stroke="currentColor" strokeWidth="2" strokeLinejoin="round" />
            </svg>


            {fillValue > 0 && (
                <span
                    style={{
                        position: 'absolute',
                        inset: 0,
                        width: `${widthPercentage}%`,
                        overflow: 'hidden',
                        pointerEvents: 'none'
                    }}
                >
                    <svg
                        width={size}
                        height={size}
                        viewBox="0 0 24 24"
                        fill="none"
                        xmlns="http://www.w3.org/2000/svg"
                        style={{ position: 'absolute', top: 0, left: 0, display: 'block' }}
                    >
                        <path d={starPath} fill="currentColor" stroke="currentColor" strokeWidth="2" strokeLinejoin="round" />
                    </svg>
                </span>
            )}
        </span>
    );
};