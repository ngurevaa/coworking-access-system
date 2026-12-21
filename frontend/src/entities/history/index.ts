export interface RoomVisit {
    id: number;
    userId: number;
    roomId: number;
    roleAtEntry: string;
    enteredAt: string;
    exitedAt: string | null;
}

export interface AccessEvent {
    id: number;
    userId: number;
    roomId: number | null;
    eventType: string;
    success: boolean;
    reason: string | null;
    createdAt: string;
}
