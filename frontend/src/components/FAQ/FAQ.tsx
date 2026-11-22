import React from "react";
import FAQItem from "./FAQItem/FAQItem";
import "./FAQ.scss";

const questions = [
    {
        title: "Как изменить настройки приложения?",
        description:
            "Откройте раздел настроек, выберите необходимые параметры и сохраните изменения.",
    },
    {
        title: "Как найти нужную информацию?",
        description:
            "Воспользуйтесь поиском или перейдите в соответствующий раздел приложения.",
    },
    {
        title: "Можно ли изменить сохранённые данные?",
        description:
            "Да, откройте нужную запись, внесите изменения и сохраните результат.",
    },
    {
        title: "Что делать, если возникла ошибка?",
        description:
            "Попробуйте обновить страницу. Если проблема сохраняется, повторите действие позже.",
    },
    {
        title: "Как получить дополнительную информацию?",
        description:
            "Ознакомьтесь с доступными разделами приложения или обратитесь к справочным материалам.",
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