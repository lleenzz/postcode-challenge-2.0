import React, { useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import { AuthError, authErrorMessage, requestPasswordReset } from "../../../api/auth";
import Input from "../../../components/Input/Input";
import Button from "../../../components/Button/Button";
import AuthLayout from "../AuthLayout/AuthLayout";
import { AlertCircle } from "lucide-react";
import "./ForgotPassword.scss";

const ForgotPassword: React.FC = () => {
    const { search, state } = useLocation();
    const navigate = useNavigate();
    const [email, setEmail] = useState(typeof state?.email === "string" ? state.email : "");
    const [message, setMessage] = useState("");
    const request = useMutation({gcTime: 0, mutationFn: requestPasswordReset});

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (request.isPending) return;
        setMessage("");
        const address = email.trim();
        request.mutate(address, {
            onSuccess: () => navigate(`/auth/reset-password${search}`, {replace: true, state: {email: address}}),
            onError: (error) => setMessage(error instanceof AuthError && error.status === 503
                ? "Восстановление пароля временно недоступно. Попробуйте позже."
                : authErrorMessage(error, "Не удалось запросить код. Проверьте e-mail и попробуйте ещё раз.")),
        });
    };

    return (
        <AuthLayout>
            <form className="auth-form-inner" onSubmit={handleSubmit}>
                <h1 className="auth-form-title">Восстановление пароля</h1>
                <p className="auth-form-desc">
                    Введите e-mail, указанный при регистрации.
                </p>

                <div className="auth-field-group">
                    <Input
                        label="E-mail"
                        type="email"
                        autoComplete="email"
                        maxLength={254}
                        required
                        disabled={request.isPending}
                        placeholder="name@example.ru"
                        variant="filled"
                        inputSize="lg"
                        value={email}
                        onChange={(event) => {
                            setEmail(event.target.value);
                            setMessage("");
                        }}
                    />
                </div>

                {message && (
                    <div className="auth-alert-message error" role="alert">
                        <AlertCircle size={16} />
                        <span>{message}</span>
                    </div>
                )}

                <Button
                    text={request.isPending ? "Запрашиваем код…" : "Получить код"}
                    variant="btn-blue"
                    type="submit"
                    disabled={request.isPending}
                    className="auth-submit-btn"
                />

                <div className="auth-form-footer">
                    <Link to={`/auth/login${search}`} state={{email}} className="auth-link">
                        ← Вернуться ко входу
                    </Link>
                </div>
            </form>
        </AuthLayout>
    );
};

export default ForgotPassword;
