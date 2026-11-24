import React from "react";
import "./AuthLayout.scss";

interface AuthLayoutProps {
    children: React.ReactNode;
}

const AuthLayout: React.FC<AuthLayoutProps> = ({ children }) => {
    return (
        <main className="authorization">
            <div className="container-page">
                <section className="authorization-form">{children}</section>
            </div>
            <section className="authorization-banner" aria-hidden="true" />
        </main>
    );
};

export default AuthLayout;
