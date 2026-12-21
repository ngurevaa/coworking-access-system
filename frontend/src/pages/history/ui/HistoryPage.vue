<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';

import type { AccessEvent, RoomVisit } from '@/entities/history';
import type { IRoom } from '@/entities/room';

import {
    listAccessEvents,
    listVisits,
} from '../api';
import { listRooms } from '@/pages/rooms/api/rooms';

import { UiButton } from '@/shared/ui/button';

type Tab = 'visits' | 'events';

const activeTab = ref<Tab>('visits');
const visits = ref<RoomVisit[]>([]);
const events = ref<AccessEvent[]>([]);
const rooms = ref<IRoom[]>([]);
const isLoading = ref(false);
const error = ref('');

const selectedRoomId = ref<number | null>(null);
const from = ref('');
const to = ref('');
const limit = ref(50);
const offset = ref(0);

const controller = new AbortController();

const currentItems = computed(() =>
    activeTab.value === 'visits' ? visits.value : events.value,
);
const hasMore = computed(() => currentItems.value.length >= limit.value);

function toIso(value: string): string | undefined {
    return value ? new Date(value).toISOString() : undefined;
}

function currentFilter() {
    return {
        roomId: selectedRoomId.value ?? undefined,
        from: toIso(from.value),
        to: toIso(to.value),
        limit: limit.value,
        offset: offset.value,
    };
}

async function load(reset = true) {
    if (isLoading.value) return;
    isLoading.value = true;
    error.value = '';

    if (reset) {
        offset.value = 0;
    }

    const filter = currentFilter();

    try {
        if (activeTab.value === 'visits') {
            const data = await listVisits(filter, controller.signal);
            visits.value = reset ? data : [...visits.value, ...data];
        } else {
            const data = await listAccessEvents(filter, controller.signal);
            events.value = reset ? data : [...events.value, ...data];
        }
    } catch (reason) {
        if (!controller.signal.aborted) {
            error.value = (reason as Error).message;
        }
    } finally {
        if (!controller.signal.aborted) {
            isLoading.value = false;
        }
    }
}

async function loadRooms() {
    try {
        rooms.value = await listRooms(controller.signal);
    } catch {
        // Если список помещений не загрузился, фильтр по помещению просто останется пустым.
    }
}

function loadMore() {
    offset.value += limit.value;
    void load(false);
}

function switchTab(tab: Tab) {
    if (activeTab.value === tab) return;
    activeTab.value = tab;
    void load(true);
}

function applyFilters() {
    void load(true);
}

function resetFilters() {
    selectedRoomId.value = null;
    from.value = '';
    to.value = '';
    limit.value = 50;
    void load(true);
}

function formatDateTime(value: string | null): string {
    if (!value) return '—';
    return new Date(value).toLocaleString('ru-RU');
}

function eventLabel(type: string): string {
    switch (type) {
        case 'entry':
            return 'Вход';
        case 'exit':
            return 'Выход';
        default:
            return type;
    }
}

function reasonLabel(reason: string | null): string {
    if (!reason) return '—';
    const map: Record<string, string> = {
        room_not_found: 'Помещение не найдено',
        room_inactive: 'Помещение неактивно',
        user_inactive: 'Пользователь неактивен',
        invalid_pass: 'Некорректный пропуск',
        pass_expired: 'Пропуск истёк',
        access_denied: 'Нет доступа',
        room_full: 'Нет свободных мест',
        guest_seats_full: 'Места для гостей заняты',
        already_inside: 'Уже внутри',
    };
    return map[reason] ?? reason;
}

onMounted(() => {
    void loadRooms();
    void load(true);
});

onBeforeUnmount(() => {
    controller.abort();
});
</script>

<template>
    <div class="workspace history-page">

        <div class="history-page__header">
            <p
                role="heading"
                aria-level="1"
                class="page-title"
            >История</p>
            <p class="page-note">Посещения и события доступа.</p>
        </div>

        <section
            class="workspace__section history-page__panel"
            aria-label="История посещений и событий доступа"
        >
            <div
                class="history-page__tabs"
                role="tablist"
            >
                <button
                    type="button"
                    role="tab"
                    :aria-selected="activeTab === 'visits'"
                    class="history-page__tab"
                    :class="{ 'history-page__tab--active': activeTab === 'visits' }"
                    @click="switchTab('visits')"
                >Посещения</button>
                <button
                    type="button"
                    role="tab"
                    :aria-selected="activeTab === 'events'"
                    class="history-page__tab"
                    :class="{ 'history-page__tab--active': activeTab === 'events' }"
                    @click="switchTab('events')"
                >События доступа</button>
            </div>

            <form
                class="history-page__filters"
                @submit.prevent="applyFilters"
            >
                <label class="history-page__field history-page__field--wide">
                    <span class="page-note">Помещение</span>
                    <select v-model="selectedRoomId">
                        <option :value="null">Все помещения</option>
                        <option
                            v-for="room in rooms"
                            :key="room.id"
                            :value="room.id"
                        >{{ room.name }}</option>
                    </select>
                </label>
                <label class="history-page__field">
                    <span class="page-note">С</span>
                    <input
                        v-model="from"
                        type="datetime-local"
                    >
                </label>
                <label class="history-page__field">
                    <span class="page-note">По</span>
                    <input
                        v-model="to"
                        type="datetime-local"
                    >
                </label>
                <div class="history-page__actions">
                    <UiButton
                        block
                        type="submit"
                    >Применить</UiButton>
                    <button
                        type="button"
                        class="history-page__reset"
                        @click="resetFilters"
                    >Сбросить</button>
                </div>
            </form>

            <p
                v-if="error"
                class="page-error"
                role="alert"
            >{{ error }}</p>

            <div
                v-else-if="isLoading && !currentItems.length"
                class="history-page__loading"
                role="status"
            >
                <p class="page-note">Загружаем историю…</p>
            </div>

            <template v-else-if="currentItems.length">
                <ul
                    v-if="activeTab === 'visits'"
                    class="history-page__list"
                >
                    <li
                        v-for="visit in visits"
                        :key="visit.id"
                        class="history-page__item"
                    >
                        <div class="history-page__item-head">
                            <span class="history-page__room">
                                {{ rooms.find((r) => r.id === visit.roomId)?.name ?? `Помещение #${visit.roomId}` }}
                            </span>
                        </div>
                        <p class="page-note">
                            Вход: {{ formatDateTime(visit.enteredAt) }}
                        </p>
                        <p class="page-note">
                            Выход: {{ formatDateTime(visit.exitedAt) }}
                        </p>
                    </li>
                </ul>

                <ul
                    v-else
                    class="history-page__list"
                >
                    <li
                        v-for="event in events"
                        :key="event.id"
                        class="history-page__item"
                    >
                        <div class="history-page__item-head">
                            <span class="history-page__room">
                                {{ event.roomId
                                    ? (rooms.find((r) => r.id === event.roomId)?.name ?? `Помещение #${event.roomId}`)
                                    : 'Без помещения' }}
                            </span>
                            <span
                                class="history-page__status"
                                :class="event.success
                                    ? 'history-page__status--ok'
                                    : 'history-page__status--fail'"
                            >{{ event.success ? 'Успешно' : 'Отказ' }}</span>
                        </div>
                        <p class="page-note">
                            {{ eventLabel(event.eventType) }} · {{ formatDateTime(event.createdAt) }}
                        </p>
                        <p
                            v-if="!event.success && event.reason"
                            class="page-note"
                        >Причина: {{ reasonLabel(event.reason) }}</p>
                    </li>
                </ul>

                <UiButton
                    v-if="hasMore"
                    block
                    :disabled="isLoading"
                    @click="loadMore"
                >{{ isLoading ? 'Загружаем…' : 'Показать ещё' }}</UiButton>
            </template>

            <div
                v-else
                class="history-page__empty"
                role="status"
            >
                <p class="page-note">Записей пока нет.</p>
            </div>
        </section>
    </div>
</template>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.workspace.history-page {
    width: min(100%, 560px);
    margin-inline: auto;
    gap: 12px;
    padding-block: clamp(20px, 3vw, 28px) 28px;
}

.history-page__header {
    display: grid;
    gap: 8px;
}

.history-page .page-title {
    font-size: clamp(1.75rem, 4vw, 2.5rem);
}

.history-page__back {
    width: fit-content;
    font-size: 0.875rem;
}

.history-page__panel {
    display: grid;
    gap: 16px;
    padding: 20px;
    border-radius: map.get(theme.$tokens, 'radius-m');
}

.history-page__tabs {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 4px;
    padding: 4px;
    border-radius: map.get(theme.$tokens, 'radius-s');
    background: map.get(theme.$tokens, 'c-bg');
}

.history-page__tab {
    padding: 8px 12px;
    border: none;
    border-radius: map.get(theme.$tokens, 'radius-s');
    background: transparent;
    color: map.get(theme.$tokens, 'c-text-muted');
    font: inherit;
    font-size: 0.875rem;
    cursor: pointer;
}

.history-page__tab--active {
    background: map.get(theme.$tokens, 'c-surface');
    color: map.get(theme.$tokens, 'c-primary');
    font-weight: 600;
}

.history-page__filters {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
}

.history-page__field {
    display: grid;
    gap: 4px;
}

.history-page__field--wide {
    grid-column: 1 / -1;
}

.history-page__field input,
.history-page__field select {
    width: 100%;
    box-sizing: border-box;
    padding: 8px 10px;
    border: 1px solid map.get(theme.$tokens, 'c-border');
    border-radius: map.get(theme.$tokens, 'radius-s');
    background: map.get(theme.$tokens, 'c-surface');
    font: inherit;
    font-size: 0.875rem;
}

.history-page__actions {
    grid-column: 1 / -1;
    display: grid;
    gap: 8px;
}

.history-page__reset {
    border: none;
    background: transparent;
    color: map.get(theme.$tokens, 'c-text-muted');
    font: inherit;
    font-size: 0.8125rem;
    cursor: pointer;
    text-decoration: underline;
}

.history-page__list {
    display: grid;
    gap: 10px;
    margin: 0;
    padding: 0;
    list-style: none;
}

.history-page__item {
    display: grid;
    gap: 4px;
    padding: 12px;
    border: 1px solid map.get(theme.$tokens, 'c-border');
    border-radius: map.get(theme.$tokens, 'radius-s');
    background: map.get(theme.$tokens, 'c-surface');
}

.history-page__item-head {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: 8px;
}

.history-page__room {
    font-weight: 600;
}

.history-page__role {
    color: map.get(theme.$tokens, 'c-text-muted');
    font-size: 0.8125rem;
}

.history-page__status {
    font-size: 0.8125rem;
    font-weight: 600;
}

.history-page__status--ok {
    color: map.get(theme.$tokens, 'c-primary');
}

.history-page__status--fail {
    color: map.get(theme.$tokens, 'c-pending');
}

.history-page__loading,
.history-page__empty {
    display: grid;
    place-items: center;
    min-height: 160px;
    text-align: center;
}

@media (width <= 600px) {
    .history-page__filters {
        grid-template-columns: minmax(0, 1fr);
    }
}
</style>