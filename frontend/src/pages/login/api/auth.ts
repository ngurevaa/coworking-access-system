import type {
    ICurrentUserResponse,
    ILoginPayload,
    IRegisterFieldError,
    IRegisterPayload,
} from './dto/auth';

export async function getCurrentUser(): Promise<ICurrentUserResponse | undefined> {
    const response = await fetch('/api/auth/me');
    if (response.status === 401) {
        return undefined;
    }
    if (!response.ok) {
        throw new Error('Не удалось проверить вход');
    }
    return response.json();
}

export async function login(payload: ILoginPayload): Promise<void> {
    const response = await fetch('/api/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
    });
    if (!response.ok) {
        const body = await response.json().catch(() => undefined) as { error?: string } | undefined;
        const message = response.status < 500 ? body?.error : undefined;
        throw new Error(message || 'Не удалось войти. Попробуйте ещё раз');
    }
}

export async function register(payload: IRegisterPayload): Promise<IRegisterFieldError | undefined> {
    const response = await fetch('/api/auth/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
    });
    if (response.ok) {
        return undefined;
    }
    const body = await response.json().catch(() => undefined) as Partial<IRegisterFieldError> | undefined;
    if (body?.field && body.error) {
        return { field: body.field, error: body.error };
    }
    const message = response.status < 500 ? body?.error : undefined;
    throw new Error(message || 'Не удалось зарегистрироваться. Попробуйте ещё раз');
}

export async function logout(): Promise<void> {
    const response = await fetch('/api/auth/logout', { method: 'POST' });
    if (!response.ok && response.status !== 401) {
        throw new Error('Не удалось выйти. Попробуйте ещё раз');
    }
}
