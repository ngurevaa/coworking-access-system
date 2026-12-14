import type { IRoom } from '@/entities/room';
import { request } from '@/shared/api/request';

export async function listRooms(): Promise<IRoom[]> {
    return (await request('/api/rooms')).json();
}
