export interface IUser {
    id: number;
    email: string;
    name: string;
    role: 'admin' | 'employee' | 'guest';
}

export const roleLabels = {
    admin: 'Администратор',
    employee: 'Сотрудник',
    guest: 'Гость',
} as const satisfies Record<IUser['role'], string>;
