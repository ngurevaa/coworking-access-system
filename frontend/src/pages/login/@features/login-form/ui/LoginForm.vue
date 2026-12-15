<script setup lang="ts">
import {
    nextTick,
    ref,
} from 'vue';

import type {
    ILoginPayload,
    IRegisterFieldError,
    IRegisterPayload,
} from '../../../api/dto/auth';

import { UiButton } from '@/shared/ui/button';
import { UiInput } from '@/shared/ui/input';
import { UiPasswordInput } from '@/shared/ui/password-input';

interface IProps {
    loading: boolean;
    error: string;
    isRegistration: boolean;
    fieldError?: IRegisterFieldError;
}

const {
    loading,
    error,
    isRegistration,
    fieldError,
} = defineProps<IProps>();

const emit = defineEmits<{
    submit: [payload: ILoginPayload];
    'clear-field-error': [field: keyof IRegisterPayload];
    register: [payload: IRegisterPayload];
}>();

const email = defineModel<string>('email', { required: true });
const name = ref('');
const password = ref('');
const localError = ref<IRegisterFieldError>();

const requiredMessages = {
    name: 'Введите имя',
    email: 'Введите адрес электронной почты',
    password: 'Введите пароль',
} as const satisfies Record<keyof IRegisterPayload, string>;

function errorFor(field: keyof IRegisterPayload) {
    if (localError.value?.field === field) {
        return localError.value.error;
    }
    return fieldError?.field === field ? fieldError.error : undefined;
}

function clearError(field: keyof IRegisterPayload) {
    if (localError.value?.field === field) {
        localError.value = undefined;
    }
    emit('clear-field-error', field);
}

async function onSubmit(event: SubmitEvent) {
    if (loading) {
        return;
    }
    const form = event.currentTarget as HTMLFormElement;
    const invalid = form.querySelector<HTMLInputElement>('input:invalid');
    if (invalid) {
        const field = invalid.name as keyof IRegisterPayload;
        const message = invalid.validity.typeMismatch
            ? 'Введите адрес в формате name@example.com'
            : requiredMessages[field];
        localError.value = { field, error: message };
        await nextTick();
        invalid.focus();
        return;
    }
    localError.value = undefined;
    if (isRegistration) {
        emit('register', {
            name: name.value,
            email: email.value,
            password: password.value,
        });
    } else {
        emit('submit', {
            email: email.value,
            password: password.value,
        });
        password.value = '';
    }
}
</script>

<template>
    <form
        class="login-form"
        novalidate
        @submit.prevent="onSubmit"
    >
        <UiInput
            v-if="isRegistration"
            v-model="name"
            autocomplete="name"
            name="name"
            label="Имя"
            :error="errorFor('name')"
            maxlength="100"
            :disabled="loading"
            required
            @update:model-value="clearError('name')"
        />
        <UiInput
            v-model="email"
            autocomplete="username"
            name="email"
            label="Электронная почта"
            placeholder="name@example.com"
            :error="errorFor('email')"
            type="email"
            maxlength="254"
            :disabled="loading"
            required
            @update:model-value="clearError('email')"
        />
        <UiPasswordInput
            v-model="password"
            :autocomplete="isRegistration ? 'new-password' : 'current-password'"
            name="password"
            label="Пароль"
            :hint="isRegistration ? 'Не меньше 12 символов.' : undefined"
            :error="errorFor('password')"
            :disabled="loading"
            required
            @update:model-value="clearError('password')"
        />
        <p
            v-if="error"
            class="login-form__error"
            role="alert"
        >
            {{ error }}
        </p>
        <UiButton
            type="submit"
            :loading="loading"
            block
        >
            {{ isRegistration ? 'Создать аккаунт' : 'Войти' }}
        </UiButton>
    </form>
</template>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.login-form {
    display: grid;
    gap: 20px;
}

.login-form__error {
    margin: 0;

    color: map.get(theme.$tokens, 'c-danger');
    font-size: 14px;
}
</style>
