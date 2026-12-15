import type { IUser } from '@/entities/user';

export interface ILoginPayload {
    email: string;
    password: string;
}

export interface IRegisterPayload {
    name: string;
    email: string;
    password: string;
}

export interface IRegisterFieldError {
    field: keyof IRegisterPayload;
    error: string;
}

export type ICurrentUserResponse = IUser;
