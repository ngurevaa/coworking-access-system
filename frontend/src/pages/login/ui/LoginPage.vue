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
    isRestoring,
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
    <section
        class="login-page"
        aria-labelledby="login-title"
    >
        <div class="login-page__heading">
            <h1
                id="login-title"
                ref="title"
                class="page-title"
                tabindex="-1"
            >
                {{ isRegistration ? 'Регистрация' : 'Вход в коворкинг' }}
            </h1>
            <p v-if="isRegistration">После регистрации вы получите роль гостя.</p>
        </div>
        <div class="login-page__sheet">
            <p
                v-if="isRestoring"
                class="page-note"
                role="status"
            >
                Проверяем сессию…
            </p>
            <template v-else-if="hasSessionCheckFailed">
                <p
                    class="page-error"
                    role="alert"
                >
                    {{ error }}
                </p>
                <UiButton @click="restoreSession">Повторить проверку</UiButton>
            </template>
            <template v-else>
                <p
                    v-if="registrationDone"
                    class="login-page__success"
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
                <div class="login-page__alternate">
                    <span>{{ isRegistration ? 'Уже есть аккаунт?' : 'Впервые в коворкинге?' }}</span>
                    <button
                        type="button"
                        class="login-page__switch"
                        :disabled="isLoading"
                        @click="switchForm"
                    >
                        {{ isRegistration ? 'Вернуться ко входу' : 'Зарегистрироваться' }}
                    </button>
                </div>
                <a
                    v-if="isRegistration"
                    class="login-page__scan-link"
                    href="/scan"
                >Эмулятор турникета</a>
            </template>
        </div>
    </section>
</template>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.login-page {
    display: grid;
    grid-template-columns: minmax(0, 0.94fr) minmax(0, 1fr);
    gap: clamp(24px, 7vw, 100px);
    align-items: start;

    max-width: 1032px;
    margin-inline: auto;
    padding-block: clamp(44px, 12vh, 118px) 48px;
}

.login-page__heading {
    display: grid;
    gap: 16px;

    padding-top: 21px;
    border-top: 1px solid map.get(theme.$tokens, 'c-border-strong');

    color: map.get(theme.$tokens, 'c-text-muted');
}

.login-page__heading .page-title {
    color: map.get(theme.$tokens, 'c-text');
}

.login-page__sheet {
    display: grid;
    gap: 16px;

    min-width: 0;
    padding: clamp(16px, 3vw, 32px);
    border: 1px solid map.get(theme.$tokens, 'c-border');

    background: map.get(theme.$tokens, 'c-surface');
}

.login-page__alternate {
    display: flex;
    flex-wrap: wrap;
    gap: 0 8px;
    align-items: center;

    padding-top: 6px;
    border-top: 1px solid map.get(theme.$tokens, 'c-border');

    color: map.get(theme.$tokens, 'c-text-muted');
    font-size: 0.875rem;
}

.login-page__switch {
    min-height: 44px;
    padding: 0;
    border: 0;

    color: map.get(theme.$tokens, 'c-primary');
    font-weight: 650;
    text-decoration: underline;
    text-underline-offset: 3px;

    background: transparent;

    cursor: pointer;
}

.login-page__switch:hover:not(:disabled) {
    text-decoration-thickness: 2px;
}

.login-page__switch:disabled {
    opacity: 0.65;
}

.login-page__scan-link {
    justify-self: start;
    align-content: center;
    min-height: 44px;
}

.login-page__success {
    padding: 10px 12px;

    color: map.get(theme.$tokens, 'c-success');
    font-size: 0.875rem;

    background: map.get(theme.$tokens, 'c-success-soft');
}

@media (max-width: 760px) {
    .login-page {
        grid-template-columns: minmax(0, 1fr);
        gap: 20px;

        max-width: 480px;
        padding-block: 28px 36px;
    }

    .login-page__heading {
        padding-top: 0;
        border-top: 0;
    }
}
</style>
