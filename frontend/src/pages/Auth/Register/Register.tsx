import React, { useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import { authErrorMessage, register } from "../../../api/auth";
import Input from "../../../components/Input/Input";
import Button from "../../../components/Button/Button";
import Checkbox from "../../../components/Checkbox/Checkbox";
import AuthLayout from "../AuthLayout/AuthLayout";
import { WarningIcon } from "../../../assets/icons/WarningIcon";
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
            <form onSubmit={handleSubmit} className="register-container">
                <h1 className="authorization-form-title">Регистрация в Почта Премиум</h1>
                <Input
                    label="E-mail"
                    type="email"
                    placeholder="name@example.ru"
                    variant="filled"
                    inputSize="lg"
                    value={email}
                    error={isSubmitted && !email.trim()}
                    onChange={(event) => setEmail(event.target.value)}
                />
                <div className="authorization-form-password-group">
                    <Input
                        label="Пароль"
                        type="password"
                        placeholder="••••••••••••"
                        variant="filled"
                        inputSize="lg"
                        value={password}
                        autoComplete="new-password"
                        error={isSubmitted && !validPassword}
                        onChange={(event) => setPassword(event.target.value)}
                    />
                    <span className="authorization-form-hint">Пароль должен содержать не менее 12 символов</span>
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
                <div className="authorization-form-checkbox-wrapper">
                    <Checkbox
                        checked={agreed}
                        error={isSubmitted && !agreed}
                        onChange={(event) => setAgreed(event.target.checked)}
                        label="Я даю согласие на обработку моего email для создания аккаунта и входа в Почта Премиум."
                    />
                </div>
                <div className="authorization-form-actions">
                    <Button text={registration.isPending ? "Создаём аккаунт…" : "Создать аккаунт"} variant="btn-black" type="submit" disabled={registration.isPending} />
                </div>
                {message && (
                    <div className="register-form-error" role="alert">
                        <WarningIcon />
                        <span>{message}</span>
                    </div>
                )}
                <span className="authorization-form-switch">
                    Уже есть аккаунт?{" "}
                    <Link to={`/auth/login${search}`} className="authorization-form-register-link">
                        Войти
                    </Link>
                </span>
            </form>
        </AuthLayout>
    );
};

export default Register;
