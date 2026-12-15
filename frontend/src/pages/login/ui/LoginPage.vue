<script setup lang="ts">
import {
    ref,
    useTemplateRef,
    watch,
} from 'vue';

import type {
    ILoginPayload,
    IRegisterPayload,
} from '../api/dto/auth';

import { LoginForm } from '../@features/login-form';
import type { useLoginPage } from '../model/useLoginPage';
import { UiButton } from '@/shared/ui/button';

interface IProps {
    session: ReturnType<typeof useLoginPage>;
}

const { session } = defineProps<IProps>();

const emit = defineEmits<{
    login: [payload: ILoginPayload];
}>();

const {
    error,
    isLoading,
    registrationError,
    isRegistration,
    registrationDone,
    switchForm,
    hasSessionCheckFailed,
    restoreSession,
    submitRegistration,
} = session;

const email = ref('');
const title = useTemplateRef('title');

watch(isRegistration, () => title.value?.focus(), { flush: 'post' });

function clearFieldError(field: keyof IRegisterPayload) {
    if (registrationError.value?.field === field) {
        registrationError.value = undefined;
    }
}
</script>

<template>
    <div class="login-page">
        <div class="login-page__promo">
            <p class="login-page__brand">Коворкинг</p>
            <p class="login-page__intro">Управление доступом в рабочие пространства</p>
        </div>

        <div class="login-page__main">
            <div class="login-page__card">
                <p
                    ref="title"
                    class="login-page__title"
                    role="heading"
                    aria-level="1"
                    tabindex="-1"
                >
                    <template v-if="isRegistration">Регистрация</template>
                    <template v-else>Вход в коворкинг</template>
                </p>

                <div
                    v-if="hasSessionCheckFailed"
                    class="login-page__content"
                >
                    <p
                        v-if="error"
                        class="login-page__error"
                        role="alert"
                    >
                        {{ error }}
                    </p>
                    <UiButton
                        :loading="isLoading"
                        block
                        @click="restoreSession"
                    >
                        Повторить проверку
                    </UiButton>
                </div>
                <template v-else>
                    <p
                        v-if="registrationDone"
                        class="login-page__message"
                        role="status"
                    >
                        Аккаунт создан. Войдите с указанным паролем.
                    </p>
                    <LoginForm
                        :key="String(isRegistration)"
                        v-model:email="email"
                        :is-registration="isRegistration"
                        :error="error"
                        :field-error="registrationError"
                        :loading="isLoading"
                        @submit="emit('login', $event)"
                        @register="submitRegistration"
                        @clear-field-error="clearFieldError"
                    />
                    <UiButton
                        variant="secondary"
                        :disabled="isLoading"
                        block
                        @click="switchForm"
                    >
                        {{ isRegistration ? 'Вернуться ко входу' : 'Зарегистрироваться' }}
                    </UiButton>
                </template>
            </div>
        </div>
    </div>
</template>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.login-page {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));

    min-height: 100dvh;
}

.login-page__promo {
    display: grid;
    gap: 24px;
    align-content: center;

    padding: clamp(32px, 6vw, 80px);

    color: map.get(theme.$tokens, 'c-primary-contrast');

    background: linear-gradient(150deg, map.get(theme.$tokens, 'c-primary'), map.get(theme.$tokens, 'c-primary-hover'));
}

.login-page__brand,
.login-page__intro,
.login-page__title,
.login-page__error,
.login-page__message {
    margin: 0;
}

.login-page__brand {
    font-weight: 600;
}

.login-page__intro {
    max-width: 20ch;

    font-size: clamp(28px, 4vw, 48px);
    font-weight: 700;
    line-height: 1.15;
    text-wrap: balance;
}

.login-page__main {
    display: grid;
    place-items: center;

    padding: 24px;
}

.login-page__card,
.login-page__content {
    display: grid;
    gap: 20px;

    min-width: 0;
}

.login-page__card {
    box-sizing: border-box;
    width: min(100%, 420px);
    padding: clamp(20px, 4vw, 36px);

    background: map.get(theme.$tokens, 'c-surface');
    border-radius: map.get(theme.$tokens, 'radius-l');
    box-shadow: map.get(theme.$tokens, 'shadow-card');
}

.login-page__title {
    font-size: 28px;
    font-weight: 700;
    line-height: 1.2;
}

.login-page__message {
    color: map.get(theme.$tokens, 'c-text-muted');
    font-size: 14px;
    overflow-wrap: anywhere;
}

.login-page__error {
    color: map.get(theme.$tokens, 'c-danger');
    font-size: 14px;
}

@media (max-width: 760px) {
    .login-page {
        grid-template-columns: minmax(0, 1fr);
    }

    .login-page__promo {
        display: none;
    }
}
</style>
