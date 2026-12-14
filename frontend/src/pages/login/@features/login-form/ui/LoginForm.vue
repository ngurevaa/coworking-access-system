<script setup lang="ts">
import { ref } from 'vue';

import type {
    ILoginPayload,
    IRegisterPayload,
} from '../../../api/dto/auth';

import { UiButton } from '@/shared/ui/button';
import { UiInput } from '@/shared/ui/input';
import { UiPasswordInput } from '@/shared/ui/password-input';

interface IProps {
    loading: boolean;
    error: string;
    isRegistration: boolean;
}

const {
    loading,
    error,
    isRegistration,
} = defineProps<IProps>();

const emit = defineEmits<{
    submit: [payload: ILoginPayload];
    register: [payload: IRegisterPayload];
}>();

const email = defineModel<string>('email', { required: true });
const name = ref('');
const password = ref('');
const passwordError = ref('');

function onSubmit() {
    if (loading) {
        return;
    }
    if (isRegistration) {
        const length = new TextEncoder().encode(password.value).length;
        if (length < 12 || length > 72) {
            passwordError.value = 'Пароль должен занимать от 12 до 72 байт';
            return;
        }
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
        @submit.prevent="onSubmit"
    >
        <UiInput
            v-if="isRegistration"
            v-model="name"
            autocomplete="name"
            label="Имя"
            maxlength="100"
            :disabled="loading"
            required
        />
        <UiInput
            v-model="email"
            autocomplete="username"
            label="Электронная почта"
            placeholder="name@example.com"
            type="email"
            maxlength="254"
            :disabled="loading"
            required
        />
        <UiPasswordInput
            v-model="password"
            :autocomplete="isRegistration ? 'new-password' : 'current-password'"
            label="Пароль"
            :hint="isRegistration ? '12–72 байта. Кириллица и эмодзи занимают больше одного байта.' : undefined"
            :error="passwordError"
            :disabled="loading"
            required
            @update:model-value="passwordError = ''"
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
