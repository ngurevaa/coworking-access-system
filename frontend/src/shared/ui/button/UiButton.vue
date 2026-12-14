<template>
    <button
        :type="type"
        class="ui-button" :class="[`ui-button--${variant}`, { 'ui-button--block': block }]"
        :disabled="disabled || loading"
        :aria-busy="loading"
    >
        <span
            v-if="loading"
            class="ui-button__spinner"
            aria-hidden="true"
        ></span>
        <span
            v-else-if="$slots.icon"
            class="ui-button__icon"
            aria-hidden="true"
        >
            <slot name="icon" ></slot>
        </span>
        <span class="ui-button__label">
            <slot ></slot>
        </span>
    </button>
</template>

<script setup lang="ts">
import type { ButtonType,
    ButtonVariant } from './types';

defineOptions({ name: 'UiButton' });

interface IProps {
    variant?: ButtonVariant;
    type?: ButtonType;
    loading?: boolean;
    disabled?: boolean;
    block?: boolean;
}

const {
    variant = 'primary',
    type = 'button',
    loading = false,
    disabled = false,
    block = false,
} = defineProps<IProps>();
</script>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.ui-button {
    cursor: pointer;

    display: inline-flex;
    gap: 10px;
    align-items: center;
    justify-content: center;

    min-height: 48px;
    padding: 0 20px;
    border: 1px solid transparent;
    border-radius: map.get(theme.$tokens, 'radius-m');

    font-weight: 600;
    line-height: 1;

    transition:
        background-color 0.15s ease,
        border-color 0.15s ease,
        color 0.15s ease;
}

.ui-button:focus-visible {
    outline: none;
    box-shadow: 0 0 0 4px map.get(theme.$tokens, 'c-focus-ring');
}

.ui-button:disabled {
    cursor: not-allowed;

    opacity: 0.6;
}

.ui-button[aria-busy='true'] {
    cursor: progress;

    opacity: 0.85;
}

.ui-button--block {
    width: 100%;
}

.ui-button--primary {
    color: map.get(theme.$tokens, 'c-primary-contrast');

    background: map.get(theme.$tokens, 'c-primary');
}

.ui-button--primary:hover:not(:disabled) {
    background: map.get(theme.$tokens, 'c-primary-hover');
}

.ui-button--secondary {
    border-color: map.get(theme.$tokens, 'c-border');

    color: map.get(theme.$tokens, 'c-text');

    background: map.get(theme.$tokens, 'c-surface');
}

.ui-button--secondary:hover:not(:disabled) {
    border-color: map.get(theme.$tokens, 'c-border-strong');

    background: map.get(theme.$tokens, 'c-bg');
}

.ui-button--danger {
    color: map.get(theme.$tokens, 'c-danger');

    background: map.get(theme.$tokens, 'c-danger-soft');
}

.ui-button--danger:hover:not(:disabled) {
    background: color-mix(in srgb, map.get(theme.$tokens, 'c-danger-soft'), map.get(theme.$tokens, 'c-danger') 14%);
}

.ui-button--danger:focus-visible {
    box-shadow: 0 0 0 4px color-mix(in srgb, map.get(theme.$tokens, 'c-danger') 25%, transparent);
}

.ui-button__icon {
    display: inline-flex;

    width: 20px;
    height: 20px;
}

.ui-button__spinner {
    width: 18px;
    height: 18px;
    border: 2px solid currentcolor;
    border-right-color: transparent;
    border-radius: 50%;

    animation: ui-button-spin 0.7s linear infinite;
}

@keyframes ui-button-spin {
    to {
        transform: rotate(360deg);
    }
}
</style>
