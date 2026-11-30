import React, { useState } from "react";
import { Link, Navigate, useLocation, useNavigate } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AuthError, authErrorMessage, loadSession, login } from "../../../api/auth";
import Input from "../../../components/Input/Input";
import Button from "../../../components/Button/Button";
import AuthLayout from "../AuthLayout/AuthLayout";
import { AlertCircle } from "lucide-react";
import "./Login.scss";

const Login: React.FC = () => {
    const location = useLocation();
    const [email, setEmail] = useState(typeof location.state?.email === "string" ? location.state.email : "");
    const [password, setPassword] = useState("");
    const [message, setMessage] = useState("");

    const navigate = useNavigate();
    const returnTo = new URLSearchParams(location.search).get("return");
    const from = location.state?.from;
    const cabinetPath = typeof from?.pathname === "string" && /^\/(?:profile|business)(?:\/[a-z0-9-]+)*$/.test(from.pathname)
        ? from.pathname + (typeof from.search === "string" && from.search.startsWith("?") ? from.search : "")
        : "/profile";
    const destination = returnTo === "calculator" ? "/calculator"
        : returnTo === "subscription" ? "/profile/subscription"
        : returnTo === "metrics" ? "/admin/demand" : cabinetPath;
    const queryClient = useQueryClient();
    const session = useQuery({queryKey: ["session"], queryFn: ({signal}) => loadSession(signal), retry: false});
    const signIn = useMutation({gcTime: 0, mutationFn: login});

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (signIn.isPending) return;

        if (!email.trim() || !password) {
            setMessage("Заполните e-mail и пароль.");
            return;
        }

        setMessage("");
        signIn.mutate({email: email.trim(), password}, {
            onSuccess: async () => {
                setPassword("");
                await queryClient.invalidateQueries({queryKey: ["session"]});
                navigate(destination, {replace: true});
            },
            onSettled: () => signIn.reset(),
            onError: (error) => setMessage(error instanceof AuthError && error.status === 401
                ? "Неверный e-mail или пароль."
                : authErrorMessage(error, "Не удалось войти. Попробуйте ещё раз.")),
        });
    };

    if (session.isPending) {
        return <AuthLayout><p role="status">Проверяем сессию…</p></AuthLayout>;
    }
    if (session.isError) {
        return (
            <AuthLayout>
                <div className="auth-alert-message error" role="alert">
                    <AlertCircle size={16} />
                    <span>Не удалось проверить сессию.</span>
                </div>
                <Button text="Повторить" variant="btn-blue" className="auth-submit-btn" onClick={() => void session.refetch()} />
            </AuthLayout>
        );
    }

    if (session.data) return <Navigate to={destination} replace />;

    return (
        <AuthLayout>
            <form onSubmit={handleSubmit} className="auth-form-inner">
                {/* Switcher Tab */}
                <div className="auth-form-tabs">
                    <button type="button" className="auth-form-tab active">Вход</button>
                    <Link to={`/auth/register${location.search}`} className="auth-form-tab">Регистрация</Link>
                </div>

                <h1 className="auth-form-title">Вход в аккаунт</h1>
                <p className="auth-form-desc">Войдите для доступа к привилегиям подписки</p>

                {location.state?.registered === true && (
                    <div className="auth-alert-message success" role="status">
                        Аккаунт создан. Теперь можно войти.
                    </div>
                )}
                {location.state?.passwordReset === true && (
                    <div className="auth-alert-message success" role="status">
                        Пароль изменён. Войдите с новым паролем.
                    </div>
                )}

                <div className="auth-field-group">
                    <Input
                        label="E-mail"
                        type="email"
                        autoComplete="username"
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

                    <div className="auth-password-wrapper">
                        <Input
                            label="Пароль"
                            type="password"
                            autoComplete="current-password"
                            placeholder="••••••••••••"
                            variant="filled"
                            inputSize="lg"
                            value={password}
                            onChange={(event) => {
                                setPassword(event.target.value);
                                setMessage("");
                            }}
                            error={Boolean(message && !password)}
                        />
                        <div className="auth-forgot-row">
                            <Link to={`/auth/forgot-password${location.search}`} state={{email}} className="auth-forgot-link">
                                Забыли пароль?
                            </Link>
                        </div>
                    </div>
                </div>

                {message && (
                    <div className="auth-alert-message error" role="alert">
                        <AlertCircle size={16} />
                        <span>{message}</span>
                    </div>
                )}

                <Button
                    text={signIn.isPending ? "Входим…" : "Войти"}
                    variant="btn-blue"
                    type="submit"
                    disabled={signIn.isPending}
                    className="auth-submit-btn"
                />

                <div className="auth-form-footer">
                    <span>Нет аккаунта?</span>
                    <Link to={`/auth/register${location.search}`} className="auth-link">
                        Зарегистрироваться
                    </Link>
                </div>
            </form>
        </AuthLayout>
    );
};

export default Login;
