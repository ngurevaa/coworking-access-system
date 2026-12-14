import type {
    ICurrentUserResponse,
    ILoginPayload,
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
        const message = response.status === 401 ? 'Неверный email или пароль' : 'Не удалось войти. Попробуйте ещё раз';
        throw new Error(message);
    }
}

export async function register(payload: IRegisterPayload): Promise<void> {
    const response = await fetch('/api/auth/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
    });
    if (response.status === 409) {
        throw new Error('Этот email уже зарегистрирован');
    }
    if (response.status === 400) {
        throw new Error('Проверьте имя, email и длину пароля');
    }
    if (!response.ok) {
        throw new Error('Не удалось зарегистрироваться. Попробуйте ещё раз');
    }
}

export async function logout(): Promise<void> {
    const response = await fetch('/api/auth/logout', { method: 'POST' });
    if (!response.ok) {
        throw new Error('Не удалось выйти. Попробуйте ещё раз');
    }
}
