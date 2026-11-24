import React, { useState } from "react";
import { Link } from "react-router-dom";
import Input from "../../../components/Input/Input";
import Button from "../../../components/Button/Button";
import AuthLayout from "../AuthLayout/AuthLayout";
import "./Login.scss";

const Login: React.FC = () => {
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");
    const [message, setMessage] = useState("");

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();

        if (!email.trim() || !password) {
            setMessage("Заполните e-mail и пароль.");
            return;
        }

        setMessage("Форма готова к подключению сервиса авторизации.");
    };

    return (
        <AuthLayout>
            <form onSubmit={handleSubmit} className="login-container">
                <h2 className="authorization-form-title">Вход в Почта Премиум</h2>
                <Input
                    label="E-mail"
                    type="email"
                    placeholder="name@example.ru"
                    variant="filled"
                    inputSize="lg"
                    value={email}
                    onChange={(event) => {
                        setEmail(event.target.value);
                        setMessage("");
                    }}
                    error={Boolean(message && !email.trim())}
                />
                <div className="authorization-form-password-group">
                    <Input
                        label="Пароль"
                        type="password"
                        placeholder="••••••••••••"
                        variant="filled"
                        inputSize="md"
                        value={password}
                        onChange={(event) => {
                            setPassword(event.target.value);
                            setMessage("");
                        }}
                        error={Boolean(message && !password)}
                    />
                    <Link to="/auth/forgot-password" className="authorization-form-forgot-link">
                        Забыли пароль?
                    </Link>
                </div>
                {message && <span className="register-field-error">{message}</span>}
                <div className="authorization-form-actions">
                    <Button text="Войти" variant="btn-black" type="submit" />
                </div>
                <span className="authorization-form-switch">
                    Нет аккаунта?{" "}
                    <Link to="/auth/register" className="authorization-form-register-link">
                        Зарегистрироваться
                    </Link>
                </span>
            </form>
        </AuthLayout>
    );
};

export default Login;
