import React from "react";
import FAQItem from "./FAQItem/FAQItem";
import "./FAQ.scss";

const questions = [
    {
        title: "Нужен ли Интернет во время прохождения маршрута?",
        description:
            "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Nam hendrerit pulvinar dapibus. Praesent nec mauris rutrum, aliquam sem in, sodales nunc.",
    },
    {
        title: "Как начисляются бонусы и как их использовать?",
        description:
            "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Nam hendrerit pulvinar dapibus. Praesent nec mauris rutrum, aliquam sem in, sodales nunc.",
    },
    {
        title: "Можно ли использовать бонусы вместе со скидками в заведениях?",
        description:
            "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Nam hendrerit pulvinar dapibus. Praesent nec mauris rutrum, aliquam sem in, sodales nunc.",
    },
    {
        title: "Как стать партнером Тур.Крафт?",
        description:
            "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Nam hendrerit pulvinar dapibus. Praesent nec mauris rutrum, aliquam sem in, sodales nunc.",
    },
    {
        title: "Есть ли у приложения программа лояльности для постоянных пользователей?",
        description:
            "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Nam hendrerit pulvinar dapibus. Praesent nec mauris rutrum, aliquam sem in, sodales nunc.",
    },
];

interface FAQProps {
    variant?: "default" | "gray";
    className?: string;
}

const FAQ: React.FC<FAQProps> = ({ variant = "default", className = "" }) => {
    return (
        <section className={`faq faq-${variant} ${className}`}>
            <div className="container">
                <div className="faq-content">
                    <h3 className="faq-title">Часто задаваемые вопросы</h3>

                    <div className="faq-list">
                        {questions.map((question, index) => (
                            <FAQItem
                                key={index}
                                title={question.title}
                                description={question.description}
                            />
                        ))}
                    </div>
                </div>
            </div>
        </section>
    );
};

export default FAQ;