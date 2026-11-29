const base = "/api/auth";

export interface Credentials {
    email: string;
    password: string;
}

export const validPassword = (password: string) =>
    [...password].length >= 12 && new TextEncoder().encode(password).length <= 256;

export interface AuthSession {
    id: number;
    role: "customer" | "platform_admin";
}

export class AuthError extends Error {
    readonly status: number;

    constructor(status: number) {
        super("Запрос не выполнен");
        this.status = status;
    }
}

export function authErrorMessage(error: unknown, fallback: string): string {
    if (error instanceof AuthError && error.status === 429) {
        return "Слишком много попыток. Попробуйте через 10 минут.";
    }
    return fallback;
}

interface CsrfResponse {
    token: string;
    consentVersion: string;
}

let pendingCsrf: Promise<CsrfResponse> | undefined;

export function getCsrf(): Promise<CsrfResponse> {
    pendingCsrf ??= fetchCsrf().finally(() => { pendingCsrf = undefined; });
    return pendingCsrf;
}

async function fetchCsrf(): Promise<CsrfResponse> {
    const response = await fetch(base + "/csrf", {credentials: "same-origin"});
    if (!response.ok) throw new AuthError(response.status);
    return readJson<CsrfResponse>(response);
}

async function post(path: string, token: string, body?: object) {
    const response = await fetch(base + path, {
        method: "POST",
        headers: {"X-CSRF-Token": token, ...(body && {"Content-Type": "application/json"})},
        body: body && JSON.stringify(body),
        credentials: "same-origin",
    });
    if (!response.ok) throw new AuthError(response.status);
}

export async function register(input: Credentials & {personalDataConsent: boolean}) {
    const {token, consentVersion} = await getCsrf();
    await post("/register", token, {...input, consentVersion});
}

export async function login(input: Credentials) {
    const {token} = await getCsrf();
    await post("/login", token, input);
}

export async function requestPasswordReset(email: string) {
    const {token} = await getCsrf();
    await post("/password-reset/request", token, {email});
}

export async function confirmPasswordReset(input: Credentials & {code: string}) {
    const {token} = await getCsrf();
    await post("/password-reset/confirm", token, input);
}

export async function logout() {
    const {token} = await getCsrf();
    await post("/logout", token);
}

export async function loadSession(signal: AbortSignal): Promise<AuthSession | null> {
    const response = await fetch(base + "/session?optional=true", {signal, credentials: "same-origin"});
    if (response.status === 401) return null;
    if (!response.ok) throw new AuthError(response.status);
    return readJson<AuthSession | null>(response);
}
import { readJson } from './http';

