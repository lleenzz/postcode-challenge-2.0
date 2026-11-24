const base = "/api/auth";
const consentVersion = "registration-v1";

export interface Credentials {
    email: string;
    password: string;
}

interface AuthSession {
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

async function csrf() {
    const response = await fetch(base + "/csrf");
    if (!response.ok) throw new AuthError(response.status);
    return await response.json() as {token: string; consentVersion: string};
}

async function post(path: string, token: string, body?: object) {
    const response = await fetch(base + path, {
        method: "POST",
        headers: {"X-CSRF-Token": token, ...(body && {"Content-Type": "application/json"})},
        body: body && JSON.stringify(body),
    });
    if (!response.ok) throw new AuthError(response.status);
}

export async function register(input: Credentials & {personalDataConsent: boolean}) {
    const {token} = await csrf();
    await post("/register", token, {...input, consentVersion});
}

export async function login(input: Credentials) {
    const {token} = await csrf();
    await post("/login", token, input);
}

export async function logout() {
    const {token} = await csrf();
    await post("/logout", token);
}

export async function loadSession(signal: AbortSignal): Promise<AuthSession | null> {
    const response = await fetch(base + "/session", {signal});
    if (response.status === 401) return null;
    if (!response.ok) throw new AuthError(response.status);
    return await response.json() as AuthSession;
}
