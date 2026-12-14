export interface ILoginPayload {
    email: string;
    password: string;
}

export interface IRegisterPayload {
    name: string;
    email: string;
    password: string;
}

export interface ICurrentUserResponse {
    id: number;
    email: string;
    name: string;
    role: 'admin' | 'employee' | 'guest';
}
