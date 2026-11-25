import React, { useState } from "react";
import { Link, Navigate, useLocation, useNavigate } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AuthError, authErrorMessage, loadSession, login } from "../../../api/auth";
import Input from "../../../components/Input/Input";
import Button from "../../../components/Button/Button";
import AuthLayout from "../AuthLayout/AuthLayout";
import "./Login.scss";

const Login: React.FC = () => {
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");
    const [message, setMessage] = useState("");

    const location = useLocation();
    const navigate = useNavigate();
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
                navigate("/profile", {replace: true});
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
                <p role="alert">Не удалось проверить сессию.</p>
                <Button text="Повторить" variant="btn-black" onClick={() => void session.refetch()} />
            </AuthLayout>
        );
    }

    if (session.data) {
        return (
            <AuthLayout>
                <h2 className="authorization-form-title">Вы вошли в Почта Премиум</h2>
                {session.data.role === "customer" && <Link to="/subscription">Моя подписка</Link>}
                <Button
                    text={signOut.isPending ? "Выходим…" : "Выйти на всех устройствах"}
                    variant="btn-black"
                    disabled={signOut.isPending}
                    onClick={() => signOut.mutate(undefined, {
                        onSettled: () => queryClient.invalidateQueries({queryKey: ["session"]}),
                    })}
                />
                {signOut.isError && <p role="alert">Не удалось завершить сессии. Попробуйте ещё раз.</p>}
            </AuthLayout>
        );
    }


    return (
        <AuthLayout>
            <form onSubmit={handleSubmit} className="login-container">
                <h2 className="authorization-form-title">Вход в Почта Премиум</h2>
                {location.state?.registered === true && <p role="status">Аккаунт создан. Теперь можно войти.</p>}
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
                <div className="authorization-form-password-group">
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
                    <Link to="/auth/forgot-password" className="authorization-form-forgot-link">
                        Забыли пароль?
                    </Link>
                </div>
                {message && <span className="register-field-error" role="alert">{message}</span>}
                <div className="authorization-form-actions">
                    <Button text={signIn.isPending ? "Входим…" : "Войти"} variant="btn-black" type="submit" disabled={signIn.isPending} />
                </div>
                <span className="authorization-form-switch">
                    Нет аккаунта?{" "}
                    <Link to="/auth/register" className="authorization-form-register-link">
                        Зарегистрироваться
                    </Link>
                </span>
            </form>
        </AuthLayout>
    );
};

export default Login;
