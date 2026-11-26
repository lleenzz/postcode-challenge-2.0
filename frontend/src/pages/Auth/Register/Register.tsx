import React, { useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import { authErrorMessage, register } from "../../../api/auth";
import Input from "../../../components/Input/Input";
import Button from "../../../components/Button/Button";
import Checkbox from "../../../components/Checkbox/Checkbox";
import AuthLayout from "../AuthLayout/AuthLayout";
import { AlertCircle } from "lucide-react";
import "./Register.scss";

const Register: React.FC = () => {
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");
    const [confirmPassword, setConfirmPassword] = useState("");
    const [agreed, setAgreed] = useState(false);
    const [isSubmitted, setIsSubmitted] = useState(false);
    const [message, setMessage] = useState("");

    const navigate = useNavigate();
    const { search } = useLocation();
    const registration = useMutation({gcTime: 0, mutationFn: register});
    const validPassword = [...password].length >= 12 && new TextEncoder().encode(password).length <= 256;
    const passwordsMatch = password === confirmPassword && password.length > 0;
    const isComplete = Boolean(email.trim() && validPassword && password && confirmPassword && agreed);

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (registration.isPending) return;
        setIsSubmitted(true);

        if (!isComplete || !passwordsMatch) {
            setMessage("Проверьте заполнение полей формы.");
            return;
        }

        setMessage("");
        registration.mutate({email: email.trim(), password, personalDataConsent: agreed}, {
            onSuccess: () => navigate(`/auth/login${search}`, {replace: true, state: {registered: true}}),
            onSettled: () => registration.reset(),
            onError: (error) => setMessage(authErrorMessage(error, "Не удалось создать аккаунт. Проверьте данные или попробуйте войти.")),
        });
    };

    return (
        <AuthLayout>
            <form onSubmit={handleSubmit} className="auth-form-inner">
                {/* Switcher Tab */}
                <div className="auth-form-tabs">
                    <Link to={`/auth/login${search}`} className="auth-form-tab">Вход</Link>
                    <button type="button" className="auth-form-tab active">Регистрация</button>
                </div>

                <h1 className="auth-form-title">Создание аккаунта</h1>
                <p className="auth-form-desc">Подключите премиальные услуги Почты России</p>

                <div className="auth-field-group">
                    <Input
                        label="E-mail"
                        type="email"
                        placeholder="name@example.ru"
                        variant="filled"
                        inputSize="lg"
                        value={email}
                        error={isSubmitted && !email.trim()}
                        onChange={(event) => {
                            setEmail(event.target.value);
                            setMessage("");
                        }}
                    />

                    <div className="auth-password-wrapper">
                        <Input
                            label="Пароль"
                            type="password"
                            placeholder="••••••••••••"
                            variant="filled"
                            inputSize="lg"
                            value={password}
                            autoComplete="new-password"
                            error={isSubmitted && !validPassword}
                            onChange={(event) => {
                                setPassword(event.target.value);
                                setMessage("");
                            }}
                        />
                        <span className="auth-hint">Пароль должен содержать не менее 12 символов</span>
                    </div>

                    <Input
                        label="Подтвердите пароль"
                        type="password"
                        placeholder="••••••••••••"
                        variant="filled"
                        inputSize="lg"
                        value={confirmPassword}
                        error={isSubmitted && !passwordsMatch}
                        onChange={(event) => {
                            setConfirmPassword(event.target.value);
                            setMessage("");
                        }}
                    />
                </div>

                <div className="auth-consent-wrapper">
                    <Checkbox
                        checked={agreed}
                        error={isSubmitted && !agreed}
                        onChange={(event) => setAgreed(event.target.checked)}
                        label="Я даю согласие на обработку моего email для создания аккаунта и входа в Почта Премиум."
                    />
                </div>

                {message && (
                    <div className="auth-alert-message error" role="alert">
                        <AlertCircle size={16} />
                        <span>{message}</span>
                    </div>
                )}

                <Button
                    text={registration.isPending ? "Создаём аккаунт…" : "Создать аккаунт"}
                    variant="btn-blue"
                    type="submit"
                    disabled={registration.isPending}
                    className="auth-submit-btn"
                />

                <div className="auth-form-footer">
                    <span>Уже есть аккаунт?</span>
                    <Link to={`/auth/login${search}`} className="auth-link">
                        Войти
                    </Link>
                </div>
            </form>
        </AuthLayout>
    );
};

export default Register;
