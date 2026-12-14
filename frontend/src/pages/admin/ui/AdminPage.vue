<script setup lang="ts">
import {
    nextTick,
    onMounted,
    ref,
    useTemplateRef,
} from 'vue';

import {
    formatDate,
    requestLabels,
} from '@/entities/employee-request';
import type { IUser } from '@/entities/user';
import { roleLabels } from '@/entities/user';

import {
    decideRequest,
    listRequests,
    listUsers,
} from '../api/admin';

import type {
    IAdminRequest,
    IDecideRequestPayload,
} from '../api/dto/admin';

import { UiButton } from '@/shared/ui/button';

const users = ref<IUser[]>([]);
const requests = ref<IAdminRequest[]>([]);
const isLoading = ref(true);
const error = ref('');
const feedback = ref('');
const activeDecision = ref<{ id: number; status: IDecideRequestPayload['status'] }>();
const requestTitle = useTemplateRef('requestTitle');

async function loadLists() {
    [users.value, requests.value] = await Promise.all([
        listUsers(),
        listRequests(),
    ]);
}

async function refresh() {
    isLoading.value = true;
    error.value = '';

    try {
        await loadLists();
    } catch (reason) {
        error.value = (reason as Error).message;
    } finally {
        isLoading.value = false;
    }
}

async function decide(row: IAdminRequest, status: IDecideRequestPayload['status']) {
    activeDecision.value = { id: row.id, status };
    error.value = '';
    feedback.value = '';

    try {
        const result = await decideRequest(row.id, { status });
        Object.assign(row, result);
        feedback.value = `Заявка: ${row.name}. ${requestLabels[status]}.`;
        await nextTick();
        requestTitle.value?.focus();
        await loadLists();
    } catch (reason) {
        error.value = (reason as Error).message;
    } finally {
        activeDecision.value = undefined;
    }
}

onMounted(refresh);
</script>

<template>
    <div class="workspace">
        <div class="record">
            <p
                role="heading"
                aria-level="1"
                class="page-title"
            >
                Администрирование
            </p>
            <UiButton
                variant="secondary"
                :loading="isLoading"
                :disabled="Boolean(activeDecision)"
                @click="refresh"
            >
                Обновить списки
            </UiButton>
        </div>
        <p
            v-if="error"
            class="page-error"
            role="alert"
        >
            {{ error }}
        </p>
        <p
            v-if="feedback"
            class="page-note"
            role="status"
        >
            {{ feedback }}
        </p>
        <p
            v-if="isLoading"
            class="page-note"
            role="status"
        >
            Загружаем пользователей и заявки…
        </p>
        <div
            v-else
            class="workspace__lists"
        >
            <div class="workspace__section">
                <p
                    ref="requestTitle"
                    role="heading"
                    aria-level="2"
                    tabindex="-1"
                    class="section-title"
                >
                    Заявки на роль сотрудника
                </p>
                <div
                    v-if="requests.length"
                    role="list"
                    aria-label="Заявки на роль сотрудника"
                >
                    <div
                        v-for="row in requests"
                        :key="row.id"
                        class="workspace__row"
                        role="listitem"
                    >
                        <div class="record">
                            <div class="record__identity">
                                <p class="record__name">{{ row.name }}</p>
                                <p class="page-note">{{ row.email }}</p>
                            </div>
                            <span
                                class="status-label"
                                :class="'status-label--' + row.status"
                            >
                                {{ requestLabels[row.status] }}
                            </span>
                        </div>
                        <p class="page-note">Подана {{ formatDate(row.createdAt) }}</p>
                        <div
                            v-if="row.status === 'pending'"
                            class="record__actions"
                        >
                            <UiButton
                                :aria-label="'Одобрить заявку: ' + row.email"
                                :loading="activeDecision?.id === row.id && activeDecision.status === 'approved'"
                                :disabled="Boolean(activeDecision)"
                                @click="decide(row, 'approved')"
                            >
                                Одобрить
                            </UiButton>
                            <UiButton
                                variant="danger"
                                :aria-label="'Отклонить заявку: ' + row.email"
                                :loading="activeDecision?.id === row.id && activeDecision.status === 'rejected'"
                                :disabled="Boolean(activeDecision)"
                                @click="decide(row, 'rejected')"
                            >
                                Отклонить
                            </UiButton>
                        </div>
                    </div>
                </div>
                <p
                    v-else-if="!error"
                    class="workspace__row page-note"
                >
                    Здесь появятся заявки, которые отправят гости.
                </p>
            </div>
            <div class="workspace__section">
                <p
                    role="heading"
                    aria-level="2"
                    class="section-title"
                >
                    Пользователи
                </p>
                <div
                    v-if="users.length"
                    role="list"
                    aria-label="Пользователи"
                >
                    <div
                        v-for="user in users"
                        :key="user.id"
                        class="workspace__row record"
                        role="listitem"
                    >
                        <div class="record__identity">
                            <p class="record__name">{{ user.name }}</p>
                            <p class="page-note">{{ user.email }}</p>
                        </div>
                        <span class="status-label">{{ roleLabels[user.role] }}</span>
                    </div>
                </div>
                <p
                    v-else-if="!error"
                    class="workspace__row page-note"
                >
                    Пользователей пока нет.
                </p>
            </div>
        </div>
    </div>
</template>
