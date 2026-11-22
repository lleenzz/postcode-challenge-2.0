import React, { useState } from "react";
import { FAQArrowIcon } from "../../../assets/icons/FAQArrowIcon";
import "./FAQItem.scss";

interface FAQItemProps {
    title: string;
    description: string;
}

const FAQItem: React.FC<FAQItemProps> = ({ title, description }) => {
    const [isOpen, setIsOpen] = useState(false);

    const toggleOpen = () => {
        setIsOpen((prev) => !prev);
    };

    return (
        <div className={`faq-item ${isOpen ? "is-open" : ""}`}>
            <div
                className="faq-item-header"
                onClick={toggleOpen}
                role="button"
                tabIndex={0}
                aria-expanded={isOpen}
            >
                <h4 className="faq-item-title">{title}</h4>

                <button
                    type="button"
                    className="faq-item-toggle"
                    tabIndex={-1}
                    aria-label={isOpen ? "Свернуть ответ" : "Развернуть ответ"}
                >
                    <FAQArrowIcon />
                </button>
            </div>

            <div className="faq-item-answer">
                <div className="faq-item-answer-inner">
                    <p>{description}</p>
                </div>
            </div>
        </div>
    );
};

export default FAQItem;