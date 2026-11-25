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
            <button
                type="button"
                className="faq-item-header"
                onClick={toggleOpen}
                aria-expanded={isOpen}
            >
                <h4 className="faq-item-title">{title}</h4>

                <span className="faq-item-toggle" aria-hidden="true">
                    <FAQArrowIcon />
                </span>
            </button>

            <div className="faq-item-answer">
                <div className="faq-item-answer-inner">
                    <p>{description}</p>
                </div>
            </div>
        </div>
    );
};

export default FAQItem;
