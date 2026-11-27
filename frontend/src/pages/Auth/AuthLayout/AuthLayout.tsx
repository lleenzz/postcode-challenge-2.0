import React from "react";
import { Link } from "react-router-dom";
import Logo from "../../../components/Logo/Logo";
import "./AuthLayout.scss";

interface AuthLayoutProps {
    children: React.ReactNode;
}

const AuthLayout: React.FC<AuthLayoutProps> = ({ children }) => {
    return (
        <main className="authorization">
            <div className="authorization-card">
                <Link className="authorization-brand" to="/" aria-label="Почта Премиум — главная"><Logo /></Link>
                <section className="authorization-form">{children}</section>
            </div>
        </main>
    );
};

export default AuthLayout;
