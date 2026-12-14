export interface IEmployeeRequest {
    id: number;
    status: 'pending' | 'approved' | 'rejected';
    createdAt: string;
    decidedAt: string | null;
}

export const requestLabels = {
    pending: 'На рассмотрении',
    approved: 'Одобрена',
    rejected: 'Отклонена',
} as const satisfies Record<IEmployeeRequest['status'], string>;

export function formatDate(value: string) {
    return new Intl.DateTimeFormat('ru-RU', {
        dateStyle: 'medium',
        timeStyle: 'short',
    }).format(new Date(value));
}
