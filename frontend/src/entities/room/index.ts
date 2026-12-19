export interface IRoom {
    id: number;
    name: string;
    capacity: number;
    employeeReservedSeats: number;
    occupied: number;
    held: number;
    ownReservation: boolean;
    available: number;
    guestLimit: number;
    guestOccupied: number;
    guestAvailable: number;
}
