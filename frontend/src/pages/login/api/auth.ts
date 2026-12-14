import type {
    ICurrentUserResponse,
    ILoginPayload,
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
        const message = response.status === 401 ? 'Неверный email или пароль' : 'Не удалось войти. Попробуйте ещё раз';
        throw new Error(message);
    }
}

export async function logout(): Promise<void> {
    const response = await fetch('/api/auth/logout', { method: 'POST' });
    if (!response.ok) {
        throw new Error('Не удалось выйти. Попробуйте ещё раз');
    }
}
