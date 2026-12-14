<script setup lang="ts">
import { LoginForm } from '../@features/login-form';
import { useLoginPage } from '../model/useLoginPage';
import { UiButton } from '@/shared/ui/button';

defineOptions({ name: 'LoginPage' });

const {
    user,
    error,
    isLoading,
    hasSessionCheckFailed,
    restoreSession,
    submitLogin,
    submitLogout,
} = useLoginPage();
</script>

<template>
    <div class="login-page">
        <div class="login-page__promo">
            <p class="login-page__brand">Коворкинг</p>
            <p class="login-page__intro">Управление доступом в рабочие пространства</p>
        </div>

        <div class="login-page__main">
            <div class="login-page__card">
                <p class="login-page__title">{{ user ? 'Личный кабинет' : 'Вход в коворкинг' }}</p>

                <div
                    v-if="user || hasSessionCheckFailed"
                    class="login-page__content"
                >
                    <div v-if="user">
                        <p class="login-page__name">{{ user.name }}</p>
                        <p class="login-page__email">{{ user.email }}</p>
                    </div>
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
                        @click="user ? submitLogout() : restoreSession()"
                    >
                        {{ user ? 'Выйти' : 'Повторить проверку' }}
                    </UiButton>
                </div>
                <LoginForm
                    v-else
                    :error="error"
                    :loading="isLoading"
                    @submit="submitLogin"
                />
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
.login-page__name,
.login-page__email,
.login-page__error {
    margin: 0;
}

.login-page__brand,
.login-page__name {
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

.login-page__email {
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
