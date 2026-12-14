import { request } from '@/shared/api/request';

import type {
    IGetRequestResponse,
    ISubmitRequestResponse,
} from './dto/requests';

export async function getRequest(): Promise<IGetRequestResponse> {
    return (await request('/api/employee-request')).json();
}

export async function submitRequest(): Promise<ISubmitRequestResponse> {
    return (await request('/api/employee-request', { method: 'POST' })).json();
}
