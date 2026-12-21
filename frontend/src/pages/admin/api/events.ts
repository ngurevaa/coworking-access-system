import type { IUser } from '@/entities/user';

import { request } from '@/shared/api/request';

export interface IAccessEvent {
    id: number;
    userId?: number;
    userName?: string;
    userEmail?: string;
    role?: IUser['role'];
    roomId?: number;
    roomName?: string;
    eventType: 'entry' | 'exit';
    success: boolean;
    reason?: string;
    createdAt: string;
}

export async function listAccessEvents(before?: number): Promise<IAccessEvent[]> {
    return (await request(`/api/admin/access-events${before ? `?before=${before}` : ''}`)).json();
}
