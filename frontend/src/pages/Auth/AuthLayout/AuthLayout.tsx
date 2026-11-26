import React from "react";
import { Link } from "react-router-dom";
import Logo from "../../../components/Logo/Logo";
import PremiumParcel3D from "../../../components/PremiumParcel3D/PremiumParcel3D";
import { ArrowLeft, Clock, Truck, PauseCircle } from "lucide-react";
import "./AuthLayout.scss";

interface AuthLayoutProps {
    children: React.ReactNode;
}

const AuthLayout: React.FC<AuthLayoutProps> = ({ children }) => {
    return (
        <main className="auth-split-layout">
            <section className="auth-main-panel">
                <header className="auth-header">
                    <Link to="/" className="auth-back-link">
                        <ArrowLeft size={16} />
                        <span>На главную</span>
                    </Link>
                    <Link to="/" className="auth-logo-link" aria-label="Почта России Премиум">
                        <Logo product="Премиум" />
                    </Link>
                </header>

                <div className="auth-card-container">
                    <div className="auth-card">
                        {children}
                    </div>
                </div>

                <footer className="auth-footer">
                    <span>© 2026 АО «Почта России». Все права защищены.</span>
                </footer>
            </section>

            <aside className="auth-brand-panel" aria-label="Преимущества Почта Премиум">
                <div className="auth-brand-glow" aria-hidden="true" />
                <div className="auth-brand-content">
                    <div className="auth-brand-badge">
                        <span>ПОЧТА РОССИИ</span>
                        <span className="auth-brand-badge-dot">•</span>
                        <span>ПРЕМИУМ</span>
                    </div>

                    <h2 className="auth-brand-title">
                        Привилегии для тех,<br />кто ценит время
                    </h2>

                    <p className="auth-brand-subtitle">
                        Единая подписка с приоритетом в отделениях, скидками на доставку и автопаузой при отсутствии отправлений.
                    </p>

                    {/* Premium 3D Parcel (compact variant) */}
                    <div className="auth-parcel-wrap" aria-hidden="true">
                        <PremiumParcel3D compact />
                    </div>

                    {/* 3 Honest Business-Model Bullet Points */}
                    <ul className="auth-features-list">
                        <li className="auth-feature-item">
                            <div className="auth-feature-icon">
                                <Clock size={20} />
                            </div>
                            <div className="auth-feature-text">
                                <strong>Зелёные часы без очереди</strong>
                                <span>Сдача онлайн-посылок за 2 минуты</span>
                            </div>
                        </li>
                        <li className="auth-feature-item">
                            <div className="auth-feature-icon">
                                <Truck size={20} />
                            </div>
                            <div className="auth-feature-text">
                                <strong>Скидка на курьера и упаковку</strong>
                                <span>И пакетная доставка всей стопки домой</span>
                            </div>
                        </li>
                        <li className="auth-feature-item">
                            <div className="auth-feature-icon">
                                <PauseCircle size={20} />
                            </div>
                            <div className="auth-feature-text">
                                <strong>Честная выгода и автопауза</strong>
                                <span>Не переплачивайте, если нет отправлений</span>
                            </div>
                        </li>
                    </ul>
                </div>
            </aside>
        </main>
    );
};

export default AuthLayout;
