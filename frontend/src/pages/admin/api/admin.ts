import { request } from '@/shared/api/request';

import type {
    IDecideRequestPayload,
    IDecideRequestResponse,
    IListRequestsResponse,
    IListUsersResponse,
} from './dto/admin';

export async function listUsers(): Promise<IListUsersResponse> {
    return (await request('/api/admin/users')).json();
}

export async function listRequests(): Promise<IListRequestsResponse> {
    return (await request('/api/admin/employee-requests')).json();
}

export async function decideRequest(id: number, payload: IDecideRequestPayload): Promise<IDecideRequestResponse> {
    return (await request(`/api/admin/employee-requests/${id}`, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
    })).json();
}
