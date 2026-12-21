import { ref } from 'vue';

import {
    getCurrentUser,
    login,
    logout,
    register,
} from '../api/auth';

import type {
    ICurrentUserResponse,
    ILoginPayload,
    IRegisterFieldError,
    IRegisterPayload,
} from '../api/dto/auth';

export function useLoginPage(initialRegistration = false) {
    const user = ref<ICurrentUserResponse>();
    const error = ref('');
    const isLoading = ref(true);
    const isRestoring = ref(true);
    const registrationError = ref<IRegisterFieldError>();
    const isRegistration = ref(initialRegistration);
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

    async function restoreSession() {
        isRestoring.value = true;
        await run(readSession, 'Не удалось проверить вход. Попробуйте ещё раз');
        isRestoring.value = false;
    }

    function submitLogin(payload: ILoginPayload) {
        return run(async () => {
            await login(payload);
            await readSession();
            if (!user.value) {
                throw new Error('Сессия не сохранилась. Проверьте настройки cookie');
            }
        }, 'Нет связи с сервером. Проверьте подключение и попробуйте войти ещё раз');
    }

    function switchForm() {
        error.value = '';
        registrationDone.value = false;
        registrationError.value = undefined;
        isRegistration.value = !isRegistration.value;
    }

    function submitRegistration(payload: IRegisterPayload) {
        return run(async () => {
            registrationError.value = undefined;
            registrationError.value = await register(payload);
            if (!registrationError.value) {
                isRegistration.value = false;
                registrationDone.value = true;
                await login({ email: payload.email, password: payload.password });
                await readSession();
            }
        }, 'Нет связи с сервером. Проверьте подключение и попробуйте зарегистрироваться ещё раз');
    }

    function submitLogout() {
        return run(async () => {
            await logout();
            registrationDone.value = false;
            user.value = undefined;
        }, 'Не удалось выйти');
    }

    return {
        user,
        error,
        isLoading,
        isRestoring,
        registrationError,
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
