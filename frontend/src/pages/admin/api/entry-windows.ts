import { request } from '@/shared/api/request';

interface IGrantEntryWindowPayload {
    userId: number;
    roomId: number;
    startsAt: string;
    endsAt: string;
}

export async function grantEntryWindow(payload: IGrantEntryWindowPayload) {
    await request('/api/admin/entry-windows', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
    });
}

export async function listGrantRooms(): Promise<{ id: number; name: string }[]> {
    return (await request('/api/rooms')).json();
}
