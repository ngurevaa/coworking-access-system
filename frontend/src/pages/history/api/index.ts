import type { AccessEvent, RoomVisit } from '@/entities/history';

import { request } from '@/shared/api/request';

export interface HistoryFilter {
    roomId?: number;
    from?: string;
    to?: string;
    limit?: number;
    offset?: number;
}

function buildQuery(filter: HistoryFilter): string {
    const params = new URLSearchParams();
    if (filter.roomId !== undefined) params.set('roomId', String(filter.roomId));
    if (filter.from) params.set('from', filter.from);
    if (filter.to) params.set('to', filter.to);
    if (filter.limit !== undefined) params.set('limit', String(filter.limit));
    if (filter.offset !== undefined) params.set('offset', String(filter.offset));
    return params.toString();
}

export async function listVisits(
    filter: HistoryFilter,
    signal?: AbortSignal,
): Promise<RoomVisit[]> {
    return (await request(`/api/visits?${buildQuery(filter)}`, { signal })).json();
}

export async function listAccessEvents(
    filter: HistoryFilter,
    signal?: AbortSignal,
): Promise<AccessEvent[]> {
    return (await request(`/api/access-events?${buildQuery(filter)}`, { signal })).json();
}
