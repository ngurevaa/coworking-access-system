import {
    onMounted,
    ref,
} from 'vue';

import {
    getCurrentUser,
    login,
    logout,
} from '../api/auth';

import type {
    ICurrentUserResponse,
    ILoginPayload,
} from '../api/dto/auth';

export function useLoginPage() {
    const user = ref<ICurrentUserResponse>();
    const error = ref('');
    const isLoading = ref(true);
    const hasSessionCheckFailed = ref(false);

    async function run(action: () => Promise<void>, fallback: string) {
        isLoading.value = true;
        error.value = '';

        try {
            await action();
        } catch (reason) {
            error.value = reason instanceof Error ? reason.message : fallback;
        } finally {
            isLoading.value = false;
        }
    }

    async function readSession() {
        try {
            user.value = await getCurrentUser();
            hasSessionCheckFailed.value = false;
        } catch (reason) {
            hasSessionCheckFailed.value = true;
            throw reason;
        }
    }

    function restoreSession() {
        return run(readSession, 'Не удалось проверить вход');
    }

    function submitLogin(payload: ILoginPayload) {
        return run(async () => {
            await login(payload);
            await readSession();
            if (!user.value) {
                throw new Error('Сессия не сохранилась. Проверьте настройки cookie');
            }
        }, 'Не удалось войти');
    }

    function submitLogout() {
        return run(async () => {
            await logout();
            user.value = undefined;
        }, 'Не удалось выйти');
    }

    onMounted(restoreSession);

    return {
        user,
        error,
        isLoading,
        hasSessionCheckFailed,
        restoreSession,
        submitLogin,
        submitLogout,
    };
}
