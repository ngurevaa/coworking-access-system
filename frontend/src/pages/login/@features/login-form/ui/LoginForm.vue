<script setup lang="ts">
import { ref } from 'vue';

import type { ILoginPayload } from '../../../api/dto/auth';

import { UiButton } from '@/shared/ui/button';
import { UiInput } from '@/shared/ui/input';
import { UiPasswordInput } from '@/shared/ui/password-input';

defineOptions({ name: 'LoginForm' });

interface IProps {
    loading: boolean;
    error: string;
}

defineProps<IProps>();

const emit = defineEmits<{
    submit: [payload: ILoginPayload];
}>();

const email = ref('');
const password = ref('');

function onSubmit() {
    emit('submit', {
        email: email.value,
        password: password.value,
    });
    password.value = '';
}
</script>

<template>
    <form
        class="login-form"
        @submit.prevent="onSubmit"
    >
        <UiInput
            v-model="email"
            autocomplete="username"
            label="Электронная почта"
            placeholder="name@example.com"
            type="email"
            :disabled="loading"
            required
        />
        <UiPasswordInput
            v-model="password"
            autocomplete="current-password"
            label="Пароль"
            :disabled="loading"
            required
        />
        <UiButton
            type="submit"
            :loading="loading"
            block
        >
            Войти
        </UiButton>
        <p
            v-if="error"
            class="login-form__error"
            role="alert"
        >
            {{ error }}
        </p>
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
