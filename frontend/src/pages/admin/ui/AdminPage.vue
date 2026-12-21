<script setup lang="ts">
import AccessEventLog from './AccessEventLog.vue';
import RoomManagement from './RoomManagement.vue';

import {
    computed,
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
const section = ref<'requests' | 'users' | 'rooms' | 'events'>('requests');
const selectedId = ref<number>();
const isDetailOpen = ref(false);
const requestTitle = useTemplateRef('requestTitle');
const queue = useTemplateRef('queue');

const selectedRequest = computed(() => requests.value.find(row => row.id === selectedId.value) ?? requests.value[0]);
const selectedUser = computed(() => users.value.find(user => user.email === selectedRequest.value?.email));

async function openRequest(id: number) {
    selectedId.value = id;
    isDetailOpen.value = true;
    await nextTick();
    if (window.matchMedia('(max-width: 760px)').matches) {
        requestTitle.value?.focus();
    }
}

async function backToQueue() {
    isDetailOpen.value = false;
    await nextTick();
    queue.value?.querySelector<HTMLButtonElement>('button[aria-pressed="true"]')?.focus();
}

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
    <div
        class="workspace admin-page"
        :class="{ 'admin-page--detail': section === 'requests' && isDetailOpen && selectedRequest && !isLoading }"
    >
        <div class="record admin-page__header">
            <h1 class="page-title">Администрирование</h1>
            <UiButton
                variant="secondary"
                :loading="isLoading"
                :disabled="Boolean(activeDecision)"
                @click="refresh"
            >
                Обновить списки
            </UiButton>
        </div>

        <div
            class="admin-page__sections"
            role="group"
            aria-label="Раздел админки"
        >
            <button
                type="button"
                :aria-pressed="section === 'requests'"
                @click="section = 'requests'"
            >
                Заявки на роль сотрудника
            </button>
            <button
                type="button"
                :aria-pressed="section === 'users'"
                @click="section = 'users'"
            >
                Пользователи
            </button>
            <button
                type="button"
                :aria-pressed="section === 'rooms'"
                @click="section = 'rooms'"
            >Помещения</button>
            <button
                type="button"
                :aria-pressed="section === 'events'"
                @click="section = 'events'"
            >Журнал событий</button>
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
            class="page-feedback"
            role="status"
        >
            {{ feedback }}
        </p>
        <p
            v-if="isLoading"
            class="page-note admin-page__empty"
            role="status"
        >
            Загружаем пользователей и заявки…
        </p>
        <div
            v-else-if="section === 'requests' && selectedRequest"
            class="admin-page__review"
            :class="{ 'admin-page__review--detail': isDetailOpen }"
        >
            <div
                ref="queue"
                class="admin-page__queue"
                role="list"
                aria-label="Заявки на роль сотрудника"
            >
                <div
                    v-for="row in requests"
                    :key="row.id"
                    role="listitem"
                >
                    <button
                        type="button"
                        class="admin-page__request"
                        :aria-pressed="row.id === selectedRequest.id"
                        :disabled="Boolean(activeDecision)"
                        @click="openRequest(row.id)"
                    >
                        <span class="record__identity">
                            <span class="record__name">{{ row.name }}</span>
                            <span class="page-note">{{ row.email }}</span>
                        </span>
                        <span class="admin-page__request-meta">
                            <span
                                class="status-label"
                                :class="'status-label--' + row.status"
                            >{{ requestLabels[row.status] }}</span>
                            <time
                                :datetime="row.createdAt"
                                class="page-note"
                            >{{ formatDate(row.createdAt) }}</time>
                        </span>
                    </button>
                </div>
            </div>

            <section
                class="admin-page__detail"
                aria-labelledby="selected-request-title"
            >
                <UiButton
                    class="admin-page__back"
                    variant="secondary"
                    :disabled="Boolean(activeDecision)"
                    @click="backToQueue"
                >
                    К заявкам
                </UiButton>
                <div class="record admin-page__detail-heading">
                    <div class="record__identity">
                        <h2
                            id="selected-request-title"
                            ref="requestTitle"
                            tabindex="-1"
                            class="section-title"
                        >
                            {{ selectedRequest.name }}
                        </h2>
                        <p class="page-note">{{ selectedRequest.email }}</p>
                    </div>
                    <span
                        class="status-label"
                        :class="'status-label--' + selectedRequest.status"
                    >{{ requestLabels[selectedRequest.status] }}</span>
                </div>
                <dl class="admin-page__facts">
                    <div v-if="selectedUser">
                        <dt>Текущая роль</dt>
                        <dd>{{ roleLabels[selectedUser.role] }}</dd>
                    </div>
                    <div>
                        <dt>Запрашиваемая роль</dt>
                        <dd>Сотрудник</dd>
                    </div>
                    <div>
                        <dt>Дата подачи</dt>
                        <dd>
                            <time :datetime="selectedRequest.createdAt">{{ formatDate(selectedRequest.createdAt) }}</time>
                        </dd>
                    </div>
                    <div v-if="selectedRequest.decidedAt">
                        <dt>Дата решения</dt>
                        <dd>
                            <time :datetime="selectedRequest.decidedAt">{{ formatDate(selectedRequest.decidedAt) }}</time>
                        </dd>
                    </div>
                </dl>
                <div
                    v-if="selectedRequest.status === 'pending'"
                    class="record__actions admin-page__actions"
                >
                    <UiButton
                        :aria-label="'Одобрить заявку: ' + selectedRequest.email"
                        :loading="activeDecision?.status === 'approved'"
                        :disabled="Boolean(activeDecision)"
                        @click="decide(selectedRequest, 'approved')"
                    >
                        Одобрить
                    </UiButton>
                    <UiButton
                        variant="danger"
                        :aria-label="'Отклонить заявку: ' + selectedRequest.email"
                        :loading="activeDecision?.status === 'rejected'"
                        :disabled="Boolean(activeDecision)"
                        @click="decide(selectedRequest, 'rejected')"
                    >
                        Отклонить
                    </UiButton>
                </div>
            </section>
        </div>
        <AccessEventLog v-else-if="section === 'events'" />
        <RoomManagement v-else-if="section === 'rooms'" />
        <template v-else-if="section === 'users'">
            <div
                v-if="users.length"
                class="admin-page__users"
                role="list"
                aria-label="Пользователи"
            >
                <div
                    v-for="user in users"
                    :key="user.id"
                    class="record admin-page__user"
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
                class="page-note admin-page__empty"
            >Пользователей пока нет.</p>
        </template>
        <p
            v-else-if="!error"
            class="page-note admin-page__empty"
        >Здесь появятся заявки, которые отправят гости.</p>
    </div>
</template>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.admin-page__header {
    align-items: end;

    margin-bottom: 4px;
}

.admin-page__sections {
    display: flex;
    flex-wrap: wrap;
    gap: 0 24px;

    border-bottom: 1px solid map.get(theme.$tokens, 'c-border');
}

.admin-page__sections button {
    min-height: 48px;
    padding: 8px 0;
    border: 0;
    border-bottom: 2px solid transparent;

    color: map.get(theme.$tokens, 'c-text-muted');
    text-align: left;

    background: transparent;

    cursor: pointer;
}

.admin-page__sections button[aria-pressed='true'] {
    border-bottom-color: map.get(theme.$tokens, 'c-pending');

    color: map.get(theme.$tokens, 'c-text');
    font-weight: 650;
}

.admin-page__sections button:hover {
    color: map.get(theme.$tokens, 'c-text');
}

.admin-page__review {
    display: grid;
    grid-template-columns: minmax(0, 1.12fr) minmax(0, 0.88fr);

    min-height: 380px;
    border: 1px solid map.get(theme.$tokens, 'c-border');

    background: map.get(theme.$tokens, 'c-surface');
}

.admin-page__queue {
    min-width: 0;
    border-right: 1px solid map.get(theme.$tokens, 'c-border');
}

.admin-page__request {
    display: grid;
    grid-template-columns: minmax(0, 1.12fr) minmax(0, 0.88fr);
    gap: 8px 16px;
    align-items: start;

    width: 100%;
    min-height: 80px;
    padding: 16px 22px;
    border: 0;
    border-bottom: 1px solid map.get(theme.$tokens, 'c-border');

    text-align: left;

    background: transparent;

    cursor: pointer;
}

.admin-page__request:focus-visible {
    outline-offset: -3px;
}

.admin-page__request:hover:not(:disabled),
.admin-page__request[aria-pressed='true'] {
    background: map.get(theme.$tokens, 'c-selected');
}

.admin-page__request span,
.admin-page__request time {
    display: block;
}

.admin-page__detail {
    min-width: 0;
    padding: clamp(18px, 3vw, 36px);
}

.admin-page__detail-heading {
    align-items: start;
}

.admin-page__detail-heading .section-title {
    font-size: clamp(1.375rem, 2.4vw, 1.875rem);
}

.admin-page__facts {
    margin: 24px 0 0;
}

.admin-page__facts div {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 6px 12px;

    padding: 12px 0;
    border-top: 1px solid map.get(theme.$tokens, 'c-border');

    font-size: 0.875rem;
}

.admin-page__facts dt {
    color: map.get(theme.$tokens, 'c-text-muted');
}

.admin-page__facts dd {
    margin: 0;

    font-weight: 600;
    overflow-wrap: anywhere;
}

.admin-page__actions {
    padding-top: 16px;
    border-top: 1px solid map.get(theme.$tokens, 'c-border');
}

.admin-page__back {
    display: none;
}

.admin-page__users,
.admin-page__empty {
    border: 1px solid map.get(theme.$tokens, 'c-border');

    background: map.get(theme.$tokens, 'c-surface');
}

.admin-page__empty,
.admin-page__user {
    padding: 16px 22px;
}

.admin-page__user + .admin-page__user {
    border-top: 1px solid map.get(theme.$tokens, 'c-border');
}

@media (max-width: 760px) {
    .admin-page__review {
        grid-template-columns: minmax(0, 1fr);

        min-height: 0;
    }

    .admin-page--detail .admin-page__header {
        position: absolute;

        width: 1px;
        height: 1px;
        overflow: hidden;

        clip-path: inset(50%);
    }

    .admin-page--detail .admin-page__header button,
    .admin-page--detail .admin-page__sections {
        display: none;
    }

    .admin-page__queue {
        border-right: 0;
    }

    .admin-page__detail,
    .admin-page__review--detail .admin-page__queue {
        display: none;
    }

    .admin-page__review--detail .admin-page__detail {
        display: block;
    }

    .admin-page__back {
        display: inline-flex;

        margin-bottom: 16px;
    }

    .admin-page__request {
        padding: 12px;
    }

    .admin-page__sections {
        gap: 0 16px;

        font-size: 0.875rem;
    }
}
</style>
