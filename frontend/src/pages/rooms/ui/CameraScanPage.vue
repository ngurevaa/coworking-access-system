<script setup lang="ts">
import {
    nextTick,
    onMounted,
    onUnmounted,
    ref,
    useTemplateRef,
} from 'vue';

import { scanRoomPass } from '../api/passes';

import { UiButton } from '@/shared/ui/button';

const video = useTemplateRef('preview');
const heading = useTemplateRef('heading');
const error = ref('');
const status = ref('');
const isStarting = ref(false);
const isScanning = ref(false);
const isSubmitting = ref(false);
const hasEntered = ref(false);
const request = new AbortController();
let stream: MediaStream | undefined;
let timer: number | undefined;

function stopCamera() {
    window.clearInterval(timer);
    stream?.getTracks().forEach(track => track.stop());
    stream = undefined;
    if (video.value) {
        video.value.srcObject = null;
    }
    isScanning.value = false;
}

async function submitCode(token: string) {
    stopCamera();
    status.value = 'Проверяем пропуск…';
    isSubmitting.value = true;
    try {
        await scanRoomPass(token, request.signal);
        hasEntered.value = true;
        status.value = 'Вход разрешён';
    } catch (reason) {
        error.value = (reason as Error).message;
        status.value = '';
    } finally {
        isSubmitting.value = false;
    }
}

async function startCamera() {
    if (isStarting.value || isScanning.value || isSubmitting.value) {
        return;
    }
    error.value = '';
    status.value = '';
    hasEntered.value = false;
    if (!navigator.mediaDevices?.getUserMedia) {
        error.value = 'Камера доступна при открытии сайта по HTTPS или на localhost.';
        return;
    }

    isStarting.value = true;
    status.value = 'Разрешите браузеру использовать камеру.';
    try {
        const media = await navigator.mediaDevices.getUserMedia({
            audio: false,
            video: { facingMode: 'environment' },
        });
        const preview = video.value;
        if (!preview || request.signal.aborted) {
            media.getTracks().forEach(track => track.stop());
            return;
        }

        stream = media;
        preview.srcObject = media;
        const { default: decodeQR } = await import('jsqr');
        if (request.signal.aborted) {
            return;
        }
        isScanning.value = true;
        await nextTick();
        await preview.play();
        if (request.signal.aborted) {
            return;
        }

        const canvas = document.createElement('canvas');
        const context = canvas.getContext('2d', { willReadFrequently: true });
        if (!context) {
            throw new Error('Canvas unavailable');
        }
        status.value = 'Камера готова к сканированию.';
        timer = window.setInterval(() => {
            if (!preview.videoWidth || preview.readyState < HTMLMediaElement.HAVE_CURRENT_DATA) {
                return;
            }
            const scale = Math.min(1, 960 / Math.max(preview.videoWidth, preview.videoHeight));
            canvas.width = Math.round(preview.videoWidth * scale);
            canvas.height = Math.round(preview.videoHeight * scale);
            context.drawImage(preview, 0, 0, canvas.width, canvas.height);
            const frame = context.getImageData(0, 0, canvas.width, canvas.height);
            const code = decodeQR(frame.data, frame.width, frame.height, { inversionAttempts: 'dontInvert' });
            if (code && /^cwp1\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$/.test(code.data)) {
                void submitCode(code.data);
            } else if (code) {
                status.value = 'Это не QR-пропуск коворкинга. Наведите камеру на пропуск.';
            }
        }, 200);
    } catch (reason) {
        stopCamera();
        status.value = '';
        if ((reason as Error).name === 'NotAllowedError') {
            error.value = 'Доступ к камере закрыт. Разрешите его в настройках сайта и попробуйте снова.';
        } else if ((reason as Error).name === 'NotFoundError') {
            error.value = 'Камера не найдена. Подключите её и попробуйте снова.';
        } else {
            error.value = 'Не удалось включить камеру. Проверьте, что камера свободна, и попробуйте снова.';
        }
    } finally {
        isStarting.value = false;
    }
}

onMounted(() => {
    heading.value?.focus({ preventScroll: true });
    void startCamera();
});

onUnmounted(() => {
    request.abort();
    stopCamera();
});
</script>

<template>
    <section
        class="workspace camera-scan"
        aria-labelledby="camera-scan-title"
    >
        <h1
            id="camera-scan-title"
            ref="heading"
            class="page-title"
            tabindex="-1"
        >Эмулятор турникета</h1>
        <p class="page-note">Наведите камеру на QR-пропуск, который посетитель открыл в разделе «Помещения».</p>
        <div class="workspace__section workspace__section--stack">
            <video
                v-show="isScanning"
                ref="preview"
                class="camera-scan__preview"
                aria-label="Изображение с камеры"
                muted
                playsinline
            ></video>
            <p
                v-if="status"
                :class="hasEntered ? 'page-feedback' : 'page-note'"
                role="status"
            >{{ status }}</p>
            <p
                v-if="error"
                class="page-error"
                role="alert"
            >{{ error }}</p>
            <div class="camera-scan__actions">
                <UiButton
                    v-if="error || hasEntered"
                    @click="startCamera"
                >{{ hasEntered ? 'Сканировать следующий QR' : 'Повторить сканирование' }}</UiButton>
                <a href="/register">К регистрации</a>
            </div>
        </div>
    </section>
</template>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.camera-scan {
    max-width: 640px;
}

.camera-scan__preview {
    display: block;

    width: 100%;
    max-height: 55vh;
    aspect-ratio: 4 / 3;
    border-radius: map.get(theme.$tokens, 'radius-m');

    background: map.get(theme.$tokens, 'c-text');

    object-fit: contain;
}

.camera-scan__actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px 20px;
}

.camera-scan__actions a {
    display: inline-flex;
    align-items: center;

    min-height: 44px;
}
</style>
