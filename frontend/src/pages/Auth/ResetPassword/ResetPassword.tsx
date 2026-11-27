import React, { useState } from "react";
import { Link } from "react-router-dom";
import Input from "../../../components/Input/Input";
import Button from "../../../components/Button/Button";
import AuthLayout from "../AuthLayout/AuthLayout";
import { AlertCircle, CheckCircle2 } from "lucide-react";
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
            <form className="auth-form-inner" onSubmit={handleSubmit}>
                <h1 className="auth-form-title">Создайте новый пароль</h1>
                <p className="auth-form-desc">Используйте не менее 8 символов для защиты аккаунта</p>

                <div className="auth-field-group">
                    <div className="auth-password-wrapper">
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
                        <span className="auth-hint">Используйте не менее 8 символов.</span>
                    </div>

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

                {message && (
                    <div className={`auth-alert-message ${passwordsMatch ? 'success' : 'error'}`} role={passwordsMatch ? "status" : "alert"}>
                        {passwordsMatch ? <CheckCircle2 size={16} /> : <AlertCircle size={16} />}
                        <span>{message}</span>
                    </div>
                )}

                <Button text="Сохранить пароль" variant="btn-blue" type="submit" className="auth-submit-btn" />

                <div className="auth-form-footer">
                    <Link to="/auth/login" className="auth-link">
                        ← Вернуться ко входу
                    </Link>
                </div>
            </form>
        </AuthLayout>
    );
};

export default ResetPassword;
