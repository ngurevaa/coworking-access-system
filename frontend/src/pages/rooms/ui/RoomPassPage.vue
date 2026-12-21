<script setup lang="ts">
import {
    onBeforeUnmount,
    onMounted,
    ref,
} from 'vue';

import {
    cancelRoomPass,
    getActiveVisit,
    issueRoomPass,
} from '../api/passes';
import { listRooms } from '../api/rooms';

import { UiButton } from '@/shared/ui/button';
import qrcode from 'qrcode-generator';

const { roomId } = defineProps<{ roomId: number }>();

const controller = new AbortController();
const roomName = ref('');
const qrImage = ref('');
const remainingSeconds = ref(0);
const isLoading = ref(false);
const isLeaving = ref(false);
const expired = ref(false);
const error = ref('');
const isInside = ref(false);
let deadline: number | null = null;
let timer: number | undefined;
let visitTimer: number | undefined;
let isCheckingVisit = false;
let currentPassId: string | null = null;
let pendingIssue: Promise<void> | undefined;

function loadPass() {
    if (isLoading.value || isLeaving.value || controller.signal.aborted) {
        return;
    }

    pendingIssue = receivePass();
}

async function receivePass() {
    isLoading.value = true;
    error.value = '';
    expired.value = false;
    qrImage.value = '';
    remainingSeconds.value = 0;
    deadline = null;

    try {
        if (!roomName.value) {
            const rooms = await listRooms(controller.signal);
            const room = rooms.find((item) => item.id === roomId);
            if (!room) {
                throw new Error('Вам недоступно это помещение');
            }
            roomName.value = room.name;
        }

        const pass = await issueRoomPass(roomId, controller.signal);
        currentPassId = pass.passId;
        const qr = qrcode(0, 'M');
        qr.addData(pass.token, 'Byte');
        qr.make();

        if (controller.signal.aborted) {
            return;
        }

        deadline = pass.deadline;
        qrImage.value = qr.createDataURL(8, 32);
        updateTimer();
    } catch (reason) {
        if (!controller.signal.aborted && !isInside.value) {
            error.value = (reason as Error).message;
        }
    } finally {
        if (!controller.signal.aborted) {
            isLoading.value = false;
        }
    }
}

async function leave(event: MouseEvent) {
    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
        return;
    }

    const destination = (event.currentTarget as HTMLAnchorElement).href;
    event.preventDefault();
    if (isLeaving.value) {
        return;
    }

    isLeaving.value = true;
    try {
        await pendingIssue;
        if (currentPassId) {
            await cancelRoomPass(roomId, currentPassId, controller.signal);
        }
        window.location.assign(destination);
    } catch {
        qrImage.value = '';
        deadline = null;
        expired.value = false;
        error.value = 'Не удалось снять резерв. Попробуйте вернуться ещё раз.';
        isLeaving.value = false;
    }
}

defineExpose({ leave });

function updateTimer() {
    if (deadline === null) {
        return;
    }

    remainingSeconds.value = Math.max(0, Math.ceil((deadline - performance.now()) / 1000));

    if (remainingSeconds.value === 0) {
        qrImage.value = '';
        deadline = null;
        expired.value = true;
    }
}

async function checkVisit() {
    if (isCheckingVisit || expired.value || isInside.value || error.value) {
        return;
    }
    isCheckingVisit = true;
    try {
        const visit = await getActiveVisit(controller.signal);
        if (visit?.roomId === roomId) {
            isInside.value = true;
            deadline = null;
            qrImage.value = '';
            currentPassId = null;
            window.clearInterval(visitTimer);
        }
    } catch {
        // The next check can recover without hiding the QR.
    } finally {
        isCheckingVisit = false;
    }
}

onMounted(() => {
    void loadPass();
    timer = window.setInterval(updateTimer, 250);
    void checkVisit();
    visitTimer = window.setInterval(() => void checkVisit(), 2_000);
    document.addEventListener('visibilitychange', updateTimer);
});

onBeforeUnmount(() => {
    controller.abort();
    window.clearInterval(timer);
    window.clearInterval(visitTimer);
    document.removeEventListener('visibilitychange', updateTimer);
});
</script>

<template>
    <div class="workspace pass-page">
        <a
            class="pass-page__back"
            href="/rooms"
            @click="leave"
        >← К помещениям</a>

        <h1 class="page-title">QR-пропуск</h1>

        <section
            class="workspace__section pass-page__panel"
            aria-label="Пропуск в помещение"
        >
            <header
                v-if="roomName"
                class="pass-page__header"
            >
                <h2 class="section-title">{{ roomName }}</h2>
                <p
                    v-if="qrImage && remainingSeconds > 0"
                    class="page-note"
                >Покажите этот QR-код сканеру на входе.</p>
            </header>

            <div
                v-if="isLeaving"
                class="pass-page__loading"
                role="status"
            >
                <p class="page-note">Снимаем резерв места…</p>
            </div>
            <p
                v-else-if="isInside"
                class="page-feedback"
                role="status"
            >Вход разрешён</p>
            <template v-else-if="qrImage && remainingSeconds > 0">
                <div class="pass-page__code">
                    <img
                        :src="qrImage"
                        alt="QR-пропуск для входа"
                        width="272"
                        height="272"
                    >
                </div>
                <div class="pass-page__expiry">
                    <div class="pass-page__countdown">
                        <p class="page-note">Действует ещё</p>
                        <span
                            class="pass-page__seconds"
                            :class="{ 'pass-page__seconds--ending': remainingSeconds <= 5 }"
                            role="timer"
                        >{{ remainingSeconds }} сек.</span>
                    </div>
                    <div
                        class="pass-page__progress"
                        role="progressbar"
                        aria-label="Оставшееся время действия пропуска"
                        aria-valuemin="0"
                        aria-valuemax="30"
                        :aria-valuenow="remainingSeconds"
                    >
                        <span :style="{ width: `${remainingSeconds / 30 * 100}%` }"></span>
                    </div>
                    <p class="page-note">Место зарезервировано до истечения срока пропуска.</p>
                </div>
            </template>
            <template v-else-if="expired">
                <p
                    class="pass-page__expired"
                    role="status"
                >Срок действия пропуска истёк. Резерв места снят.</p>
                <UiButton
                    block
                    @click="loadPass"
                >Получить новый пропуск</UiButton>
            </template>
            <template v-else-if="error">
                <p
                    class="page-error"
                    role="alert"
                >{{ error }}</p>
                <UiButton
                    block
                    @click="loadPass"
                >Получить новый пропуск</UiButton>
                <a
                    class="pass-page__alternative"
                    href="/rooms"
                    @click="leave"
                >Выбрать другое помещение</a>
            </template>
            <div
                v-else
                class="pass-page__loading"
                role="status"
            >
                <p class="page-note">Получаем QR-пропуск…</p>
            </div>
        </section>
    </div>
</template>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.workspace.pass-page {
    width: min(100%, 440px);
    margin-inline: auto;
    gap: 12px;
    padding-block: clamp(20px, 3vw, 28px) 28px;
}

.pass-page .page-title {
    font-size: clamp(1.75rem, 4vw, 2.5rem);
}

.pass-page__back {
    width: fit-content;
    font-size: 0.875rem;
}

.pass-page__panel {
    display: grid;
    gap: 16px;
    padding: 20px;
    border-radius: map.get(theme.$tokens, 'radius-m');
}

.pass-page__header {
    display: grid;
    gap: 6px;
    text-align: center;
}

.pass-page__code {
    display: grid;
    place-items: center;
    justify-self: center;
    box-sizing: border-box;
    width: min(100%, 300px);
    padding: 8px;
    border: 1px solid map.get(theme.$tokens, 'c-border');
    border-radius: map.get(theme.$tokens, 'radius-s');
    background: #fff;
}

.pass-page__code img {
    display: block;
    width: min(100%, 272px);
    height: auto;
    aspect-ratio: 1;
    image-rendering: pixelated;
}

.pass-page__expiry {
    display: grid;
    gap: 8px;
}

.pass-page__countdown {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: 8px;
}

.pass-page__seconds {
    color: map.get(theme.$tokens, 'c-primary');
    font-weight: 650;
    font-variant-numeric: tabular-nums;
}

.pass-page__seconds--ending {
    color: map.get(theme.$tokens, 'c-pending');
}

.pass-page__progress {
    overflow: hidden;
    height: 6px;
    border-radius: 999px;
    background: map.get(theme.$tokens, 'c-bg');
}

.pass-page__progress span {
    display: block;
    height: 100%;
    background: map.get(theme.$tokens, 'c-primary');
    transition: width 0.18s linear;
}

.pass-page__loading {
    display: grid;
    place-items: center;
    min-height: 240px;
    text-align: center;
}

.pass-page__expired,
.pass-page__alternative {
    text-align: center;
}

.pass-page__expired {
    color: map.get(theme.$tokens, 'c-text-muted');
}
</style>
