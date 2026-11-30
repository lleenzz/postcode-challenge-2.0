import React, { useLayoutEffect, useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { AuthError, authErrorMessage, confirmPasswordReset, validPassword } from "../../../api/auth";
import Input from "../../../components/Input/Input";
import Button from "../../../components/Button/Button";
import AuthLayout from "../AuthLayout/AuthLayout";
import { AlertCircle } from "lucide-react";
import "./ResetPassword.scss";

const ResetPassword: React.FC = () => {
    const { pathname, search, hash, state } = useLocation();
    const initialEmail = typeof state?.email === "string" ? state.email : "";
    const navigate = useNavigate();
    const [linkCredentials] = useState(() => {
        const values = new URLSearchParams(hash.slice(1));
        const email = values.get("email");
        const code = values.get("code");
        return email && code && /^[0-9]{6}$/.test(code) ? { email, code } : null;
    });
    const [email, setEmail] = useState(linkCredentials?.email ?? initialEmail);
    const queryClient = useQueryClient();
    const [code, setCode] = useState(linkCredentials?.code ?? "");
    const [password, setPassword] = useState("");
    const [confirmation, setConfirmation] = useState("");
    const [message, setMessage] = useState("");
    const reset = useMutation({gcTime: 0, mutationFn: confirmPasswordReset});

    useLayoutEffect(() => {
        if (hash) void navigate({ pathname, search }, { replace: true, state });
    }, [hash, navigate, pathname, search, state]);

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (reset.isPending) return;
        if (!validPassword(password)) {
            setMessage("Введите пароль длиной от 12 символов и не более 256 байт.");
            return;
        }
        if (password !== confirmation) {
            setMessage("Пароли должны совпадать.");
            return;
        }

        setMessage("");
        const address = email.trim();
        reset.mutate({email: address, code, password}, {
            onSuccess: async () => {
                await queryClient.invalidateQueries({queryKey: ["session"]});
                navigate(`/auth/login${search}`, {replace: true, state: {passwordReset: true, email: address}});
            },
            onSettled: () => reset.reset(),
            onError: (error) => setMessage(error instanceof AuthError && error.status === 400
                ? linkCredentials
                    ? "Ссылка недействительна или устарела. Запросите новый код."
                    : "Код неверный или истёк. Проверьте его либо запросите новый."
                : authErrorMessage(error, "Не удалось изменить пароль. Попробуйте позже.")),
        });
    };

    return (
        <AuthLayout>
            <form className="auth-form-inner" onSubmit={handleSubmit}>
                <h1 className="auth-form-title">Создайте новый пароль</h1>
                <p className="auth-form-desc auth-reset-notice" id="reset-code-hint" role="status">
                    {linkCredentials ? "Задайте новый пароль для своего аккаунта." : "Введите шестизначный код из письма."}
                    Код действует 10 минут. Проверьте папку «Спам», если письма нет во входящих.
                    Запросить код повторно можно через минуту.
                </p>

                <div className="auth-field-group">
                    {!initialEmail && !linkCredentials && (
                        <Input
                            label="E-mail"
                            type="email"
                            autoComplete="email"
                            required
                            disabled={reset.isPending}
                            variant="filled"
                            inputSize="lg"
                            value={email}
                            onChange={(event) => {
                                setEmail(event.target.value);
                                setMessage("");
                            }}
                        />
                    )}
                    {!linkCredentials && <Input
                        label="Код из письма"
                        type="text"
                        inputMode="numeric"
                        autoComplete="one-time-code"
                        aria-describedby="reset-code-hint"
                        pattern="[0-9]{6}"
                        maxLength={6}
                        required
                        disabled={reset.isPending}
                        variant="filled"
                        inputSize="lg"
                        value={code}
                        onChange={(event) => {
                            setCode(event.target.value);
                            setMessage("");
                        }}
                    />}
                    <Input
                        label="Новый пароль"
                        type="password"
                        autoComplete="new-password"
                        aria-describedby="reset-password-hint"
                        required
                        disabled={reset.isPending}
                        variant="filled"
                        inputSize="lg"
                        value={password}
                        onChange={(event) => {
                            setPassword(event.target.value);
                            setMessage("");
                        }}
                    />
                    <span className="auth-hint" id="reset-password-hint">Не менее 12 символов.</span>
                    <Input
                        label="Подтвердите пароль"
                        type="password"
                        autoComplete="new-password"
                        required
                        disabled={reset.isPending}
                        variant="filled"
                        inputSize="lg"
                        value={confirmation}
                        onChange={(event) => {
                            setConfirmation(event.target.value);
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
                    text={reset.isPending ? "Сохраняем пароль…" : "Сохранить пароль"}
                    variant="btn-blue"
                    type="submit"
                    disabled={reset.isPending}
                    className="auth-submit-btn"
                />

                <div className="auth-form-footer auth-reset-links">
                    <Link to={`/auth/forgot-password${search}`} replace state={{email}} className="auth-link">
                        Запросить новый код
                    </Link>
                    <Link to={`/auth/login${search}`} replace state={{email}} className="auth-link">
                        Вернуться ко входу
                    </Link>
                </div>
            </form>
        </AuthLayout>
    );
};

export default ResetPassword;
