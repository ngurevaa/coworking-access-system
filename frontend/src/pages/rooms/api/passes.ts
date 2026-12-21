import { request } from '@/shared/api/request';

interface IRoomPass {
    passId: string;
    roomId: number;
    token: string;
    expiresAt: string;
}

export async function issueRoomPass(roomId: number, signal: AbortSignal) {
    const startedAt = performance.now();
    const response = await request(`/api/rooms/${roomId}/passes`, {
        method: 'POST',
        signal,
    });
    const pass = await response.json() as Partial<IRoomPass> | null;
    if (!pass || pass.roomId !== roomId || typeof pass.passId !== 'string' || !/^[\da-f]{32}$/.test(pass.passId) ||
        typeof pass.token !== 'string' || !pass.token ||
        typeof pass.expiresAt !== 'string') {
        throw new Error('Не удалось получить действующий пропуск. Попробуйте ещё раз');
    }

    const expiresAt = Date.parse(pass.expiresAt);
    const serverDate = Date.parse(response.headers.get('Date') ?? '');
    const now = Number.isFinite(serverDate) ? serverDate : Date.now();
    const remaining = Math.min(30_000, expiresAt - now) - (performance.now() - startedAt);

    if (!Number.isFinite(remaining) || remaining <= 0) {
        throw new Error('Не удалось получить действующий пропуск. Попробуйте ещё раз');
    }

    return {
        passId: pass.passId,
        token: pass.token,
        deadline: performance.now() + remaining,
    };
}

export async function cancelRoomPass(roomId: number, passId: string, signal: AbortSignal) {
    await request(`/api/rooms/${roomId}/passes/${passId}`, {
        method: 'DELETE',
        signal,
    });
}

export async function scanRoomPass(token: string, signal: AbortSignal) {
    await request('/api/rooms/scan', {
        credentials: 'omit',
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ token }),
        signal,
    });
}

export async function getActiveVisit(signal?: AbortSignal): Promise<{ roomId: number } | null> {
    return (await request('/api/rooms/visit', { signal })).json();
}

export async function exitRoom(signal?: AbortSignal) {
    await request('/api/rooms/exit', { method: 'POST', signal });
}
