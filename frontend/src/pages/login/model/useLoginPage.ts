import {
    onMounted,
    ref,
} from 'vue';

import {
    getCurrentUser,
    login,
    logout,
    register,
} from '../api/auth';

import type {
    ICurrentUserResponse,
    ILoginPayload,
    IRegisterPayload,
} from '../api/dto/auth';

export function useLoginPage() {
    const user = ref<ICurrentUserResponse>();
    const error = ref('');
    const isLoading = ref(true);
    const isRegistration = ref(false);
    const registrationDone = ref(false);
    const hasSessionCheckFailed = ref(false);

    async function run(action: () => Promise<void>, fallback: string) {
        isLoading.value = true;
        error.value = '';

        try {
            await action();
        } catch (reason) {
            error.value = reason instanceof Error && !(reason instanceof TypeError) ? reason.message : fallback;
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

    function switchForm() {
        error.value = '';
        registrationDone.value = false;
        isRegistration.value = !isRegistration.value;
    }

    function submitRegistration(payload: IRegisterPayload) {
        return run(async () => {
            await register(payload);
            isRegistration.value = false;
            registrationDone.value = true;
        }, 'Не удалось зарегистрироваться');
    }

    function submitLogout() {
        return run(async () => {
            await logout();
            registrationDone.value = false;
            user.value = undefined;
        }, 'Не удалось выйти');
    }

    onMounted(restoreSession);

    return {
        user,
        error,
        isLoading,
        isRegistration,
        registrationDone,
        switchForm,
        hasSessionCheckFailed,
        restoreSession,
        submitLogin,
        submitRegistration,
        submitLogout,
    };
}
