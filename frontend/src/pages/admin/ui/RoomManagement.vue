<script setup lang="ts">
import {
    onMounted,
    ref,
} from 'vue';

import type { IRoom } from '@/entities/room';

import {
    listAdminRooms,
    saveRoom,
} from '../api/rooms';

import { UiButton } from '@/shared/ui/button';
import { UiInput } from '@/shared/ui/input';

const rooms = ref<IRoom[]>([]);
const editingId = ref<number>();
const name = ref('');
const capacity = ref('');
const reserved = ref('0');
const isLoading = ref(true);
const isSaving = ref(false);
const error = ref('');
const feedback = ref('');

async function loadRooms() {
    rooms.value = await listAdminRooms();
}

function selectRoom(room?: IRoom) {
    editingId.value = room?.id;
    name.value = room?.name ?? '';
    capacity.value = room ? String(room.capacity) : '';
    reserved.value = room ? String(room.employeeReservedSeats) : '0';
    error.value = '';
    feedback.value = '';
}

async function save() {
    if (isSaving.value) {
        return;
    }

    isSaving.value = true;
    error.value = '';
    feedback.value = '';
    try {
        const isNew = editingId.value === undefined;
        await saveRoom(editingId.value, {
            name: name.value,
            capacity: Number(capacity.value),
            employeeReservedSeats: Number(reserved.value),
        });
        await loadRooms();
        if (isNew) {
            selectRoom();
        }
        feedback.value = isNew ? 'Помещение создано' : 'Изменения сохранены';
    } catch (reason) {
        error.value = (reason as Error).message;
    } finally {
        isSaving.value = false;
    }
}

onMounted(async () => {
    try {
        await loadRooms();
    } catch (reason) {
        error.value = (reason as Error).message;
    } finally {
        isLoading.value = false;
    }
});
</script>

<template>
    <div class="room-management">
        <section class="workspace__section workspace__section--stack">
            <div class="record">
                <h2 class="section-title">Помещения</h2>
                <UiButton
                    variant="secondary"
                    :disabled="isSaving"
                    @click="selectRoom()"
                >Новое помещение</UiButton>
            </div>
            <p
                v-if="isLoading"
                class="page-note"
                role="status"
            >Загружаем помещения…</p>
            <button
                v-for="room in rooms"
                :key="room.id"
                type="button"
                class="room-management__room"
                :aria-pressed="editingId === room.id"
                :disabled="isSaving"
                @click="selectRoom(room)"
            >
                <span class="record__name">{{ room.name }}</span>
                <span class="page-note">{{ room.capacity }} мест · резерв {{ room.employeeReservedSeats }}</span>
            </button>
        </section>
        <form
            class="workspace__section workspace__section--stack"
            @submit.prevent="save"
        >
            <h2 class="section-title">{{ editingId ? 'Редактировать помещение' : 'Новое помещение' }}</h2>
            <UiInput
                v-model="name"
                label="Название"
                maxlength="100"
                required
                :disabled="isSaving"
            />
            <UiInput
                v-model="capacity"
                label="Вместимость"
                type="number"
                min="1"
                max="2147483647"
                step="1"
                required
                :disabled="isSaving"
            />
            <UiInput
                v-model="reserved"
                label="Резерв для сотрудников"
                type="number"
                min="0"
                :max="capacity || undefined"
                step="1"
                required
                :disabled="isSaving"
            />
            <p
                v-if="error"
                class="page-error"
                role="alert"
            >{{ error }}</p>
            <p
                v-if="feedback"
                class="page-feedback"
                role="status"
            >{{ feedback }}</p>
            <UiButton
                type="submit"
                :loading="isSaving"
                :disabled="isLoading"
            >{{ editingId ? 'Сохранить' : 'Создать помещение' }}</UiButton>
        </form>
    </div>
</template>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.room-management {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 300px), 1fr));
    gap: 16px;
    align-items: start;
}

.room-management__room {
    display: grid;
    gap: 4px;
    padding: 12px;
    border: 1px solid map.get(theme.$tokens, 'c-border');
    border-radius: map.get(theme.$tokens, 'radius-m');
    background: map.get(theme.$tokens, 'c-surface');
    text-align: left;
    cursor: pointer;
}

.room-management__room[aria-pressed='true'] {
    background: map.get(theme.$tokens, 'c-selected');
    border-color: map.get(theme.$tokens, 'c-primary');
}
</style>
