import type { IEmployeeRequest } from '@/entities/employee-request';
import type { IUser } from '@/entities/user';

export interface IAdminRequest extends IEmployeeRequest {
    name: string;
    email: string;
}

export interface IDecideRequestPayload {
    status: 'approved' | 'rejected';
}

export type IListUsersResponse = IUser[];
export type IListRequestsResponse = IAdminRequest[];
export type IDecideRequestResponse = IEmployeeRequest;
