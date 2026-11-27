import React, { useState } from "react";
import { Link } from "react-router-dom";
import Input from "../../../components/Input/Input";
import Button from "../../../components/Button/Button";
import AuthLayout from "../AuthLayout/AuthLayout";
import "./ResetPassword.scss";

const ResetPassword: React.FC = () => {
    const [password, setPassword] = useState("");
    const [confirmPassword, setConfirmPassword] = useState("");
    const [isSubmitted, setIsSubmitted] = useState(false);
    const [message, setMessage] = useState("");
    const passwordsMatch = password === confirmPassword && password.length > 0;

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        setIsSubmitted(true);

        setMessage(passwordsMatch
            ? "Форма готова к подключению сервиса смены пароля."
            : "Пароли должны совпадать.");
    };

    return (
        <AuthLayout>
            <form className="reset-password-container" onSubmit={handleSubmit}>
                <h1 className="authorization-form-title">Создайте новый пароль</h1>
                <div className="authorization-form-password-group">
                    <Input
                        label="Пароль"
                        type="password"
                        placeholder="••••••••••••"
                        variant="filled"
                        inputSize="lg"
                        value={password}
                        error={isSubmitted && !password}
                        onChange={(event) => setPassword(event.target.value)}
                    />
                    <span className="authorization-form-hint">Используйте не менее 8 символов.</span>
                </div>
                <div className="authorization-form-password-group">
                    <Input
                        label="Подтвердите пароль"
                        type="password"
                        placeholder="••••••••••••"
                        variant="filled"
                        inputSize="lg"
                        value={confirmPassword}
                        error={isSubmitted && !passwordsMatch}
                        onChange={(event) => setConfirmPassword(event.target.value)}
                    />
                </div>
                <div className="authorization-form-actions">
                    <Button text="Сохранить пароль" variant="btn-black" type="submit" />
                </div>
                {message && <span className="register-field-error">{message}</span>}
                <Link to="/auth/login" className="authorization-form-register-link">
                    Вернуться ко входу
                </Link>
            </form>
        </AuthLayout>
    );
};

export default ResetPassword;
