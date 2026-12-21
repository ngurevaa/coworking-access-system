import type { IRoom } from '@/entities/room';

import { request } from '@/shared/api/request';

type RoomSettings = Pick<IRoom, 'name' | 'capacity' | 'employeeReservedSeats'>;

export async function listAdminRooms(): Promise<IRoom[]> {
    return (await request('/api/rooms')).json();
}

export async function saveRoom(id: number | undefined, settings: RoomSettings) {
    await request(id ? `/api/admin/rooms/${id}` : '/api/admin/rooms', {
        method: id ? 'PATCH' : 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(settings),
    });
}
