import React, { useState } from "react";
import { Link } from "react-router-dom";
import Input from "../../../components/Input/Input";
import Button from "../../../components/Button/Button";
import AuthLayout from "../AuthLayout/AuthLayout";
import { AlertCircle, CheckCircle2 } from "lucide-react";
import "./ForgotPassword.scss";

const ForgotPassword: React.FC = () => {
    const [email, setEmail] = useState("");
    const [message, setMessage] = useState("");
    const [isSuccess, setIsSuccess] = useState(false);

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (!email.trim()) {
            setMessage("Введите e-mail.");
            setIsSuccess(false);
            return;
        }
        setMessage("Форма готова к подключению сервиса восстановления пароля.");
        setIsSuccess(true);
    };

    return (
        <AuthLayout>
            <form className="auth-form-inner" onSubmit={handleSubmit}>
                <h1 className="auth-form-title">Восстановление пароля</h1>
                <p className="auth-form-desc">
                    Введите e-mail, указанный при регистрации. После подключения сервиса мы отправим ссылку для восстановления доступа.
                </p>

                <div className="auth-field-group">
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
                        error={Boolean(message && !isSuccess && !email.trim())}
                    />
                </div>

                {message && (
                    <div className={`auth-alert-message ${isSuccess ? 'success' : 'error'}`} role={isSuccess ? "status" : "alert"}>
                        {isSuccess ? <CheckCircle2 size={16} /> : <AlertCircle size={16} />}
                        <span>{message}</span>
                    </div>
                )}

                <Button text="Отправить ссылку" variant="btn-blue" type="submit" className="auth-submit-btn" />

                <div className="auth-form-footer">
                    <Link to="/auth/login" className="auth-link">
                        ← Вернуться ко входу
                    </Link>
                </div>
            </form>
        </AuthLayout>
    );
};

export default ForgotPassword;
