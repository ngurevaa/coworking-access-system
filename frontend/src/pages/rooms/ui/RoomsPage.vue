<script setup lang="ts">
import {
    computed,
    onBeforeUnmount,
    onMounted,
    ref,
} from 'vue';

import type { IRoom } from '@/entities/room';
import type { IUser } from '@/entities/user';

import {
    exitRoom,
    getActiveVisit,
} from '../api/passes';
import { listRooms } from '../api/rooms';

import { UiButton } from '@/shared/ui/button';

const { role } = defineProps<{ role: IUser['role'] }>();

const selectedRoomStorageKey = 'coworking.selectedRoomId';
const rooms = ref<IRoom[]>([]);
const selectedRoomId = ref<number | null>(readSelectedRoomId());
const isLoading = ref(true);
const error = ref('');
let refreshTimer: number | undefined;

const activeRoomId = ref<number>();
const isExiting = ref(false);
const visitError = ref('');

async function loadVisit() {
    try {
        activeRoomId.value = (await getActiveVisit())?.roomId;
    } catch (reason) {
        visitError.value = (reason as Error).message;
    }
}

async function endVisit() {
    isExiting.value = true;
    visitError.value = '';
    try {
        await exitRoom();
        activeRoomId.value = undefined;
        await loadRooms(true);
    } catch (reason) {
        visitError.value = (reason as Error).message;
    } finally {
        isExiting.value = false;
    }
}

const selectedRoom = computed(() => rooms.value.find((room) => room.id === selectedRoomId.value));

function occupancyPercent(room: IRoom): number {
    return Math.min(100, Math.round((room.occupied / room.capacity) * 100));
}

function hasRoomPlaces(room: IRoom): boolean {
    return room.ownReservation || (role === 'guest' ? room.guestAvailable : room.available) > 0;
}

function selectionLabel(room: IRoom): string {
    if (!hasRoomPlaces(room)) {
        return 'Нет мест';
    }

    return selectedRoomId.value === room.id ? 'Выбрано' : 'Выбрать';
}

async function loadRooms(silent = false) {
    if (!silent) {
        isLoading.value = true;
        error.value = '';
    }

    try {
        rooms.value = await listRooms();
        if (!rooms.value.some((room) => room.id === selectedRoomId.value && hasRoomPlaces(room))) {
            selectedRoomId.value = null;
            window.sessionStorage.removeItem(selectedRoomStorageKey);
        }
    } catch (reason) {
        if (!silent || rooms.value.length === 0) {
            error.value = (reason as Error).message;
        }
    } finally {
        if (!silent) {
            isLoading.value = false;
        }
    }
}

function readSelectedRoomId(): number | null {
    const storedId = Number(window.sessionStorage.getItem(selectedRoomStorageKey));
    return Number.isSafeInteger(storedId) && storedId > 0 ? storedId : null;
}

function selectRoom(room: IRoom) {
    selectedRoomId.value = room.id;
    window.sessionStorage.setItem(selectedRoomStorageKey, String(room.id));
}

function continueToPass() {
    if (selectedRoom.value && hasRoomPlaces(selectedRoom.value)) {
        window.location.assign(`/rooms/${selectedRoom.value.id}/pass`);
    }
}

onMounted(() => {
    void loadVisit();
    void loadRooms();
    refreshTimer = window.setInterval(() => void loadRooms(true), 15_000);
});

onBeforeUnmount(() => {
    if (refreshTimer !== undefined) {
        window.clearInterval(refreshTimer);
    }
});
</script>

<template>
    <div class="workspace rooms-page">
        <div class="rooms-page__header">
            <p
                role="heading"
                aria-level="1"
                class="page-title"
            >
                Помещения
            </p>
            <p class="page-note">
                Выберите помещение, куда хотите пройти.
            </p>
        </div>

        <div
            v-if="activeRoomId"
            class="workspace__section workspace__section--stack"
        >
            <p>Активное посещение</p>
            <UiButton
                :loading="isExiting"
                @click="endVisit"
            >Выйти из помещения</UiButton>
        </div>
        <p
            v-if="visitError"
            class="page-error"
            role="alert"
        >{{ visitError }}</p>

        <p
            v-if="error"
            class="page-error"
            role="alert"
        >
            {{ error }}
        </p>
        <p
            v-else-if="isLoading"
            class="page-note"
            role="status"
        >
            Загружаем помещения…
        </p>
        <template v-else-if="rooms.length">
            <div
                class="rooms-page__list"
                role="list"
                aria-label="Доступные помещения"
            >
                <section
                    v-for="room in rooms"
                    :key="room.id"
                    class="rooms-page__card"
                    :class="{ 'rooms-page__card--selected': selectedRoomId === room.id }"
                    role="listitem"
                >
                    <div class="rooms-page__details">
                        <p class="rooms-page__name">{{ room.name }}</p>
                        <p class="rooms-page__fact">
                            {{ room.occupied }} из {{ room.capacity }} занято
                        </p>
                        <div
                            class="rooms-page__progress"
                            role="progressbar"
                            :aria-label="`Занято мест в помещении ${room.name}`"
                            aria-valuemin="0"
                            :aria-valuemax="room.capacity"
                            :aria-valuenow="room.occupied"
                        >
                            <span :style="{ width: `${occupancyPercent(room)}%` }"></span>
                        </div>
                        <p class="rooms-page__fact">
                            Резерв сотрудникам: {{ room.employeeReservedSeats }}
                        </p>
                    </div>
                    <div class="rooms-page__actions">
                        <div>
                            <p class="rooms-page__fact">Свободно: {{ room.available }}</p>
                            <p class="rooms-page__fact">Гостям доступно: {{ room.guestAvailable }}</p>
                        </div>
                        <UiButton
                            variant="primary"
                            :disabled="!hasRoomPlaces(room)"
                            :aria-pressed="selectedRoomId === room.id"
                            :aria-label="`${selectionLabel(room)}: ${room.name}`"
                            @click="selectRoom(room)"
                        >
                            {{ selectionLabel(room) }}
                        </UiButton>
                    </div>
                </section>
            </div>
            <div class="rooms-page__continue">
                <UiButton
                    variant="primary"
                    :disabled="!selectedRoom || !hasRoomPlaces(selectedRoom)"
                    @click="continueToPass"
                >Получить пропуск</UiButton>
            </div>
        </template>
        <p
            v-else
            class="page-note"
            role="status"
        >
            Для вашей роли пока нет доступных помещений.
        </p>
    </div>
</template>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.workspace.rooms-page {
    width: min(100%, 760px);
    margin-inline: auto;
    gap: 24px;
}

.rooms-page__header {
    display: grid;
    gap: 8px;
}

.rooms-page__list {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 16px;
}

.rooms-page__card {
    display: grid;
    grid-template-rows: 1fr auto;
    gap: 8px;
    box-sizing: border-box;

    padding: 24px;
    border: 1px solid map.get(theme.$tokens, 'c-border');
    border-radius: map.get(theme.$tokens, 'radius-m');
    background: map.get(theme.$tokens, 'c-surface');

    transition: border-color 0.15s ease;
}

.rooms-page__details {
    display: grid;
    gap: 8px;
    align-content: start;
    overflow-wrap: anywhere;
}

.rooms-page__card:hover {
    border-color: map.get(theme.$tokens, 'c-border-strong');
}

.rooms-page__card--selected {
    border-color: map.get(theme.$tokens, 'c-primary');
    box-shadow: 0 0 0 1px map.get(theme.$tokens, 'c-primary');
}

.rooms-page__name {
    color: map.get(theme.$tokens, 'c-text');
    font-size: 1.125rem;
    font-weight: 700;
}

.rooms-page__fact {
    color: map.get(theme.$tokens, 'c-text-muted');
}

.rooms-page__card--selected .rooms-page__name {
    color: map.get(theme.$tokens, 'c-primary');
}

.rooms-page__progress {
    overflow: hidden;
    height: 8px;
    border-radius: 999px;
    background: map.get(theme.$tokens, 'c-bg');
}

.rooms-page__progress span {
    display: block;
    height: 100%;
    border-radius: inherit;
    background: map.get(theme.$tokens, 'c-primary');
    transition: width 0.2s ease;
}

.rooms-page__actions {
    display: grid;
    gap: 16px;
    justify-items: start;
}

.rooms-page__continue {
    display: flex;
    justify-content: flex-end;
}

@media (width <= 600px) {
    .rooms-page__list {
        grid-template-columns: minmax(0, 1fr);
    }

    .rooms-page__card {
        padding: 18px;
    }

    .rooms-page__continue > * {
        width: 100%;
    }
}
</style>
