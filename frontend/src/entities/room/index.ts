export interface IRoom {
    id: number;
    name: string;
    capacity: number;
    employeeReservedSeats: number;
    occupied: number;
    available: number;
    guestLimit: number;
    guestOccupied: number;
    guestAvailable: number;
}
