import React, { useState } from "react";
import { Link } from "react-router-dom";
import Input from "../../../components/Input/Input";
import Button from "../../../components/Button/Button";
import Checkbox from "../../../components/Checkbox/Checkbox";
import AuthLayout from "../AuthLayout/AuthLayout";
import { WarningIcon } from "../../../assets/icons/WarningIcon";
import "./Register.scss";

const Register: React.FC = () => {
    const [email, setEmail] = useState("");
    const [name, setName] = useState("");
    const [password, setPassword] = useState("");
    const [confirmPassword, setConfirmPassword] = useState("");
    const [agreed, setAgreed] = useState(false);
    const [isSubmitted, setIsSubmitted] = useState(false);
    const [message, setMessage] = useState("");

    const passwordsMatch = password === confirmPassword && password.length > 0;
    const isComplete = Boolean(email.trim() && name.trim() && password && confirmPassword && agreed);

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        setIsSubmitted(true);

        if (!isComplete || !passwordsMatch) {
            setMessage("Проверьте заполнение полей формы.");
            return;
        }

        setMessage("Форма готова к подключению сервиса регистрации.");
    };

    return (
        <AuthLayout>
            <form onSubmit={handleSubmit} className="register-container">
                <h2 className="authorization-form-title">Регистрация в Почта Премиум</h2>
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
                <Input
                    label="Имя"
                    type="text"
                    placeholder="Введите имя"
                    variant="filled"
                    inputSize="lg"
                    value={name}
                    error={isSubmitted && !name.trim()}
                    onChange={(event) => setName(event.target.value)}
                />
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
                        label="Я соглашаюсь на обработку персональных данных и принимаю условия подписки"
                    />
                </div>
                <div className="authorization-form-actions">
                    <Button text="Создать аккаунт" variant="btn-black" type="submit" />
                </div>
                {message && (
                    <div className="register-form-error">
                        <WarningIcon />
                        <span>{message}</span>
                    </div>
                )}
                <span className="authorization-form-switch">
                    Уже есть аккаунт?{" "}
                    <Link to="/auth/login" className="authorization-form-register-link">
                        Войти
                    </Link>
                </span>
            </form>
        </AuthLayout>
    );
};

export default Register;
