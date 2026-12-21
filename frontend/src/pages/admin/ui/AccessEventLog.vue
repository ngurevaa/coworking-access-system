<script setup lang="ts">
import {
    onMounted,
    ref,
} from 'vue';

import { roleLabels } from '@/entities/user';

import {
    type IAccessEvent,
    listAccessEvents,
} from '../api/events';

import { UiButton } from '@/shared/ui/button';

const events = ref<IAccessEvent[]>([]);
const isLoading = ref(false);
const hasMore = ref(false);
const error = ref('');

const dateFormatter = new Intl.DateTimeFormat('ru-RU', {
    dateStyle: 'short',
    timeStyle: 'medium',
});

const reasons: Record<string, string> = {
    invalid_pass: 'Недействительный или использованный пропуск',
    pass_expired: 'Срок действия пропуска истёк',
    pass_used: 'Пропуск уже использован',
    access_denied: 'Нет доступа к помещению',
    room_full: 'Помещение заполнено',
    guest_seats_full: 'Нет гостевых мест',
    user_inactive: 'Пользователь неактивен',
    already_inside: 'Уже есть активное посещение',
    room_not_found: 'Помещение не найдено',
    room_inactive: 'Помещение недоступно',
};

async function load(more = false) {
    isLoading.value = true;
    error.value = '';
    try {
        const result = await listAccessEvents(more ? events.value.at(-1)?.id : undefined);
        events.value = more ? [...events.value, ...result] : result;
        hasMore.value = result.length === 100;
    } catch (reason) {
        error.value = (reason as Error).message;
    } finally {
        isLoading.value = false;
    }
}

onMounted(() => load());
</script>

<template>
    <section class="workspace__section workspace__section--stack">
        <div class="record">
            <h2 class="section-title">Журнал событий</h2>
            <UiButton
                variant="secondary"
                :loading="isLoading"
                @click="load()"
            >Обновить журнал</UiButton>
        </div>
        <p v-if="error" class="page-error" role="alert">{{ error }}</p>
        <p v-if="!events.length && !isLoading && !error" class="page-note">Событий пока нет.</p>
        <div v-if="events.length" class="event-table-scroll">
            <table class="event-table">
                <thead>
                    <tr>
                        <th scope="col">Пользователь</th>
                        <th scope="col">Роль</th>
                        <th scope="col">Время</th>
                        <th scope="col">Помещение</th>
                        <th scope="col">Событие</th>
                        <th scope="col">Описание</th>
                    </tr>
                </thead>
                <tbody>
                    <tr v-for="event in events" :key="event.id">
                        <td>
                            <div>{{ event.userName || 'Неизвестный пользователь' }}</div>
                            <div v-if="event.userEmail" class="page-note">{{ event.userEmail }}</div>
                        </td>
                        <td>{{ event.role ? roleLabels[event.role] : '—' }}</td>
                        <td>{{ dateFormatter.format(new Date(event.createdAt)) }}</td>
                        <td>{{ event.roomName || '—' }}</td>
                        <td>{{ event.eventType === 'exit' ? 'Выход' : event.success ? 'Вход' : 'Попытка входа' }}</td>
                        <td>{{ event.reason ? (reasons[event.reason] || event.reason) : '—' }}</td>
                    </tr>
                </tbody>
            </table>
        </div>
        <UiButton
            v-if="hasMore"
            variant="secondary"
            :loading="isLoading"
            @click="load(true)"
        >Показать ещё</UiButton>
    </section>
</template>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.event-table-scroll {
    overflow-x: auto;
    border: 1px solid map.get(theme.$tokens, 'c-border');
}

.event-table {
    width: 100%;
    border-collapse: collapse;
    background: map.get(theme.$tokens, 'c-surface');
    text-align: left;
}

.event-table th,
.event-table td {
    padding: 12px 16px;
    border-bottom: 1px solid map.get(theme.$tokens, 'c-border');
    vertical-align: top;
}

.event-table th {
    color: map.get(theme.$tokens, 'c-text-muted');
    font-weight: 500;
    white-space: nowrap;
}

.event-table td:nth-child(3) {
    white-space: nowrap;
}

.event-table tbody tr:last-child td {
    border-bottom: 0;
}
</style>
