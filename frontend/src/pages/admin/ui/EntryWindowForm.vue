<script setup lang="ts">
import {
    onMounted,
    ref,
} from 'vue';

import type { IUser } from '@/entities/user';

import {
    grantEntryWindow,
    listGrantRooms,
} from '../api/entry-windows';

import { UiButton } from '@/shared/ui/button';
import { UiInput } from '@/shared/ui/input';

interface IProps {
    users: IUser[];
}

defineProps<IProps>();

const rooms = ref<Awaited<ReturnType<typeof listGrantRooms>>>([]);
const userId = ref<number>();
const roomId = ref<number>();
const startsAt = ref('');
const endsAt = ref('');
const isSaving = ref(false);
const error = ref('');
const saved = ref(false);

async function save() {
    if (!userId.value || !roomId.value || isSaving.value) {
        return;
    }
    error.value = '';
    saved.value = false;
    isSaving.value = true;
    try {
        await grantEntryWindow({
            userId: userId.value,
            roomId: roomId.value,
            startsAt: new Date(startsAt.value).toISOString(),
            endsAt: new Date(endsAt.value).toISOString(),
        });
        saved.value = true;
    } catch (reason) {
        error.value = (reason as Error).message;
    } finally {
        isSaving.value = false;
    }
}

onMounted(async () => {
    try {
        rooms.value = await listGrantRooms();
    } catch (reason) {
        error.value = (reason as Error).message;
    }
});
</script>

<template>
    <form
        class="workspace__section workspace__section--stack"
        @submit.prevent="save"
    >
        <h2 class="section-title">Выдать допуск</h2>
        <label class="entry-window__field">
            Пользователь
            <select
                v-model="userId"
                required
            >
                <option
                    :value="undefined"
                    disabled
                >Выберите пользователя</option>
                <option
                    v-for="user in users"
                    :key="user.id"
                    :value="user.id"
                >{{ user.name }} · {{ user.email }}</option>
            </select>
        </label>
        <label class="entry-window__field">
            Помещение
            <select
                v-model="roomId"
                required
            >
                <option
                    :value="undefined"
                    disabled
                >Выберите помещение</option>
                <option
                    v-for="room in rooms"
                    :key="room.id"
                    :value="room.id"
                >{{ room.name }}</option>
            </select>
        </label>
        <div class="entry-window__dates">
            <UiInput
                v-model="startsAt"
                label="Начало допуска"
                type="datetime-local"
                required
            />
            <UiInput
                v-model="endsAt"
                label="Конец допуска"
                type="datetime-local"
                required
            />
        </div>
        <p class="page-note">Время указано в часовом поясе этого устройства.</p>
        <p
            v-if="error"
            class="page-error"
            role="alert"
        >{{ error }}</p>
        <p
            v-if="saved"
            class="page-feedback"
            role="status"
        >Допуск выдан</p>
        <div>
            <UiButton
                type="submit"
                :loading="isSaving"
                :disabled="!rooms.length || !users.length"
            >Выдать допуск</UiButton>
        </div>
    </form>
</template>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.entry-window__field {
    display: grid;
    gap: 6px;

    font-size: 0.875rem;
}

.entry-window__field select {
    box-sizing: border-box;
    width: 100%;
    min-height: 48px;
    padding-inline: 12px;
    border: 1px solid map.get(theme.$tokens, 'c-border-strong');
    border-radius: map.get(theme.$tokens, 'radius-m');

    color: inherit;
    font: inherit;

    background: map.get(theme.$tokens, 'c-surface');
}

.entry-window__dates {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 220px), 1fr));
    gap: 12px;
}
</style>
