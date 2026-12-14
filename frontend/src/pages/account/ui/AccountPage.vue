<script setup lang="ts">
import {
    nextTick,
    onMounted,
    ref,
    useTemplateRef,
} from 'vue';

import type { IEmployeeRequest } from '@/entities/employee-request';
import {
    formatDate,
    requestLabels,
} from '@/entities/employee-request';
import type { IUser } from '@/entities/user';
import { roleLabels } from '@/entities/user';

import {
    getRequest,
    submitRequest,
} from '../api/requests';

import { UiButton } from '@/shared/ui/button';

interface IProps {
    user: IUser;
}

const { user } = defineProps<IProps>();

const emit = defineEmits<{
    'refresh-user': [];
}>();

const request = ref<IEmployeeRequest | null>();
const error = ref('');
const isLoading = ref(true);
const isSubmitting = ref(false);
const status = useTemplateRef('status');

async function loadRequest() {
    isLoading.value = true;
    error.value = '';

    try {
        request.value = await getRequest();
        if (request.value?.status === 'approved' && user.role === 'guest') {
            emit('refresh-user');
        }
    } catch (reason) {
        error.value = (reason as Error).message;
    } finally {
        isLoading.value = false;
    }
}

async function apply() {
    isSubmitting.value = true;
    error.value = '';

    try {
        request.value = await submitRequest();
        await nextTick();
        status.value?.focus();
    } catch (reason) {
        error.value = (reason as Error).message;
    } finally {
        isSubmitting.value = false;
    }
}

onMounted(() => {
    if (user.role !== 'admin') {
        void loadRequest();
    }
});
</script>

<template>
    <div class="workspace">
        <p
            role="heading"
            aria-level="1"
            class="page-title"
        >
            Личный кабинет
        </p>

        <div class="workspace__section workspace__section--stack">
            <div class="record">
                <div class="record__identity">
                    <p class="record__name">{{ user.name }}</p>
                    <p class="page-note">{{ user.email }}</p>
                </div>
                <span class="status-label">{{ roleLabels[user.role] }}</span>
            </div>
        </div>

        <div
            v-if="user.role !== 'admin'"
            class="workspace__section workspace__section--stack"
        >
            <p
                role="heading"
                aria-level="2"
                class="section-title"
            >
                Заявка на роль сотрудника
            </p>
            <p
                v-if="isLoading"
                class="page-note"
                role="status"
            >
                Загружаем заявку…
            </p>
            <template v-else>
                <p
                    v-if="error"
                    class="page-error"
                    role="alert"
                >
                    {{ error }}
                </p>
                <div
                    v-if="request"
                    class="record"
                >
                    <p class="page-note">
                        Подана {{ formatDate(request.createdAt) }}
                    </p>
                    <span
                        ref="status"
                        tabindex="-1"
                        class="status-label"
                        :class="'status-label--' + request.status"
                    >
                        {{ requestLabels[request.status] }}
                    </span>
                </div>
                <p
                    v-else-if="request === null && user.role === 'guest' && !error"
                    class="page-note"
                >
                    Администратор рассмотрит заявку. Решение появится здесь.
                </p>
                <p
                    v-else-if="request === null && !error"
                    class="page-note"
                >
                    У вашей учётной записи уже есть роль сотрудника.
                </p>
                <div
                    v-if="user.role === 'guest' || request?.status === 'pending' || error"
                    class="record__actions"
                >
                    <UiButton
                        v-if="request === null && user.role === 'guest'"
                        :loading="isSubmitting"
                        @click="apply"
                    >
                        Подать заявку
                    </UiButton>
                    <UiButton
                        v-if="request?.status === 'pending' || error"
                        variant="secondary"
                        :disabled="isSubmitting"
                        @click="loadRequest"
                    >
                        Обновить статус
                    </UiButton>
                </div>
            </template>
        </div>
    </div>
</template>
