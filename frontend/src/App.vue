<script setup lang="ts">
import {
    nextTick,
    useTemplateRef,
} from 'vue';

import AccountPage from './pages/account';
import AdminPage from './pages/admin';
import type { ILoginPayload } from './pages/login';
import LoginPage, { useLoginPage } from './pages/login';
import { UiButton } from '@/shared/ui/button';

const session = useLoginPage();
const {
    user,
    error,
    isLoading,
    restoreSession,
    submitLogout,
} = session;

const isAdminPage = window.location.pathname.replace(/\/$/, '') === '/admin';
const main = useTemplateRef('main');

async function signIn(payload: ILoginPayload) {
    await session.submitLogin(payload);
    if (user.value) {
        await nextTick();
        main.value?.focus({ preventScroll: true });
    }
}

async function signOut() {
    await submitLogout();
    if (isAdminPage && !user.value) {
        window.location.replace('/');
    }
}
</script>

<template>
    <div class="workspace-shell">
        <a
            class="workspace-shell__skip"
            href="#workspace-main"
        >Перейти к содержимому</a>
        <header class="workspace-shell__bar">
            <div class="workspace-shell__inner">
                <p class="workspace-shell__brand">Коворкинг</p>
                <nav
                    v-if="user"
                    class="workspace-shell__nav"
                    aria-label="Основное меню"
                >
                    <a
                        href="/"
                        :aria-current="isAdminPage ? undefined : 'page'"
                    >Кабинет</a>
                    <a
                        v-if="user.role === 'admin'"
                        href="/admin"
                        :aria-current="isAdminPage ? 'page' : undefined"
                    >Админка</a>
                </nav>
                <UiButton
                    v-if="user"
                    class="workspace-shell__logout"
                    variant="secondary"
                    :loading="isLoading"
                    @click="signOut"
                >
                    Выйти
                </UiButton>
            </div>
        </header>
        <main
            id="workspace-main"
            ref="main"
            class="workspace-shell__content"
            tabindex="-1"
        >
            <LoginPage
                v-if="!user"
                :session="session"
                @login="signIn"
            />
            <template v-else>
                <p
                    v-if="error"
                    class="page-error"
                    role="alert"
                >
                    {{ error }}
                </p>
                <AccountPage
                    v-if="!isAdminPage"
                    :user="user"
                    @refresh-user="restoreSession"
                />
                <AdminPage v-else-if="user.role === 'admin'" />
                <div
                    v-else
                    class="workspace"
                >
                    <p
                        role="heading"
                        aria-level="1"
                        class="page-title"
                    >
                        Доступ ограничен
                    </p>
                    <p class="page-note">Админка доступна только администраторам.</p>
                    <a href="/">В личный кабинет</a>
                </div>
            </template>
        </main>
    </div>
</template>

<style lang="scss" src="./app/styles/workspace.scss"></style>
