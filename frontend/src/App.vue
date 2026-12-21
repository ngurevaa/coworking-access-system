<script setup lang="ts">
import {
    nextTick,
    onMounted,
    useTemplateRef,
} from 'vue';

import AccountPage from './pages/account';
import AdminPage from './pages/admin';
import type { ILoginPayload } from './pages/login';
import LoginPage, { useLoginPage } from './pages/login';
import RoomsPage, {
    CameraScanPage,
    RoomPassPage,
} from './pages/rooms';
import { UiButton } from '@/shared/ui/button';
import HistoryPage from './pages/history/ui/HistoryPage.vue';

const currentPath = window.location.pathname.replace(/\/$/, '') || '/';
const isScanPage = currentPath === '/scan';
const session = useLoginPage(currentPath === '/register');
const {
    user,
    error,
    isLoading,
    restoreSession,
    submitLogout,
} = session;

const isAdminPage = currentPath === '/admin';
const isRoomsPage = currentPath === '/' || currentPath === '/rooms' || currentPath === '/register';
const isAccountPage = currentPath === '/account';
const isHistoryPage = currentPath === '/history';
const passRoomId = Number(currentPath.match(/^\/rooms\/([1-9]\d*)\/pass$/)?.[1]);
const isPassPage = Number.isSafeInteger(passRoomId) && passRoomId > 0;
const main = useTemplateRef('main');
const roomPass = useTemplateRef('roomPass');

if (!isScanPage) {
    onMounted(restoreSession);
}

async function signIn(payload: ILoginPayload) {
    await session.submitLogin(payload);
    if (user.value) {
        await nextTick();
        main.value?.focus({ preventScroll: true });
    }
}

async function signOut() {
    await submitLogout();
    if (!user.value) {
        window.sessionStorage.removeItem('coworking.selectedRoomId');
        if (isAdminPage || isPassPage) {
            window.location.replace('/');
        }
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
                    v-if="user && !isScanPage"
                    class="workspace-shell__nav"
                    aria-label="Основное меню"
                >
                    <a
                        href="/"
                        :aria-current="isRoomsPage || isPassPage ? 'page' : undefined"
                        @click="roomPass?.leave($event)"
                    >Помещения</a>
                    <a
                        href="/account"
                        :aria-current="isAccountPage ? 'page' : undefined"
                        @click="roomPass?.leave($event)"
                    >Личный кабинет</a>
                    <a
                        href="/history"
                        :aria-current="isHistoryPage ? 'page' : undefined"
                        @click="roomPass?.leave($event)"
                    >История</a>
                    <a
                        v-if="user.role === 'admin'"
                        href="/admin"
                        :aria-current="isAdminPage ? 'page' : undefined"
                        @click="roomPass?.leave($event)"
                    >Админка</a>
                </nav>
                <UiButton
                    v-if="user && !isScanPage"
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
            <CameraScanPage v-if="isScanPage" />
            <LoginPage
                v-else-if="!user"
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
                <RoomsPage
                    v-if="isRoomsPage"
                    :role="user.role"
                />
                <RoomPassPage
                    v-else-if="isPassPage"
                    :key="user.id"
                    ref="roomPass"
                    :room-id="passRoomId"
                />
                <AccountPage
                    v-else-if="isAccountPage"
                    :user="user"
                    @refresh-user="restoreSession"
                />
                <AdminPage v-else-if="isAdminPage && user.role === 'admin'" />
                <HistoryPage v-else-if="isHistoryPage"/>
                <div
                    v-else
                    class="workspace"
                >
                    <p
                        role="heading"
                        aria-level="1"
                        class="page-title"
                    >
                        {{ isAdminPage ? 'Доступ ограничен' : 'Страница не найдена' }}
                    </p>
                    <p
                        v-if="isAdminPage"
                        class="page-note"
                    >Админка доступна только администраторам.</p>
                    <a href="/">Перейти к помещениям</a>
                </div>
            </template>
        </main>
    </div>
</template>

<style lang="scss" src="./app/styles/workspace.scss"></style>
