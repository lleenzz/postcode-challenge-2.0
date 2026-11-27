import React, { useState } from "react";
import { Link } from "react-router-dom";
import Input from "../../../components/Input/Input";
import Button from "../../../components/Button/Button";
import AuthLayout from "../AuthLayout/AuthLayout";
import "./ForgotPassword.scss";

const ForgotPassword: React.FC = () => {
    const [email, setEmail] = useState("");
    const [message, setMessage] = useState("");

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        setMessage(email.trim() ? "Форма готова к подключению сервиса восстановления пароля." : "Введите e-mail.");
    };

    return (
        <AuthLayout>
            <form className="authorization-form-forgot" onSubmit={handleSubmit}>
                <h1 className="authorization-form-title">Восстановление пароля</h1>
                <p className="authorization-form-subtitle">
                    Введите e-mail, указанный при регистрации. После подключения сервиса мы отправим ссылку для восстановления.
                </p>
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
                {message && <span className="register-field-error">{message}</span>}
                <div className="authorization-form-actions">
                    <Button text="Отправить ссылку" variant="btn-black" type="submit" />
                </div>
                <Link to="/auth/login" className="authorization-form-register-link">
                    Вернуться ко входу
                </Link>
            </form>
        </AuthLayout>
    );
};

export default ForgotPassword;
