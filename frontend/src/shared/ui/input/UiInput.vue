<template>
    <div class="ui-input" :class="[{ 'ui-input--invalid': error, 'ui-input--disabled': disabled }]">
        <label
            class="ui-input__label"
            :for="inputId"
        >
            {{ label }}
        </label>
        <div class="ui-input__control">
            <input
                :id="inputId"
                v-model="model"
                class="ui-input__field"
                :type="type"
                :disabled="disabled"
                :aria-invalid="Boolean(error)"
                :aria-describedby="error || hint ? messageId : undefined"
                v-bind="$attrs"
            >
            <div
                v-if="$slots.suffix"
                class="ui-input__suffix"
            >
                <slot name="suffix" ></slot>
            </div>
        </div>
        <p
            v-if="error"
            :id="messageId"
            class="ui-input__error"
            role="alert"
        >
            {{ error }}
        </p>
        <p
            v-else-if="hint"
            :id="messageId"
            class="ui-input__hint"
        >
            {{ hint }}
        </p>
    </div>
</template>

<script setup lang="ts">
import { useId } from 'vue';

defineOptions({
    name: 'UiInput',
    inheritAttrs: false,
});

interface IProps {
    label: string;
    type?: string;
    error?: string;
    hint?: string;
    disabled?: boolean;
}

const {
    label,
    type = 'text',
    error = '',
    hint = '',
    disabled = false,
} = defineProps<IProps>();

const model = defineModel<string>({ default: '' });

const inputId = useId();
const messageId = `${inputId}-message`;
</script>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.ui-input {
    display: grid;
    gap: 6px;
}

.ui-input__label {
    font-size: 14px;
    font-weight: 500;
}

.ui-input__control {
    position: relative;

    display: flex;
    align-items: center;
}

.ui-input__field {
    width: 100%;
    min-height: 48px;
    padding: 0 14px;
    border: 1px solid map.get(theme.$tokens, 'c-border-strong');
    border-radius: map.get(theme.$tokens, 'radius-m');

    background: map.get(theme.$tokens, 'c-surface');

    transition:
        border-color 0.15s ease,
        box-shadow 0.15s ease;
}

.ui-input__field::placeholder {
    color: map.get(theme.$tokens, 'c-text-muted');

    opacity: 0.8;
}

.ui-input__field:hover:not(:disabled) {
    border-color: map.get(theme.$tokens, 'c-border-strong');
}

.ui-input__field:focus {
    border-color: map.get(theme.$tokens, 'c-primary');

    outline: none;
    box-shadow: 0 0 0 4px map.get(theme.$tokens, 'c-focus-ring');
}

.ui-input__field:disabled {
    cursor: not-allowed;

    opacity: 0.6;
}

.ui-input__suffix {
    position: absolute;
    inset-block: 0;
    right: 4px;

    display: flex;
    align-items: center;
}

.ui-input:has(.ui-input__suffix) .ui-input__field {
    padding-right: 92px;
}
.ui-input__error,
.ui-input__hint {
    font-size: 13px;
}

.ui-input__error {
    color: map.get(theme.$tokens, 'c-danger');
}

.ui-input__hint {
    color: map.get(theme.$tokens, 'c-text-muted');
}

.ui-input--invalid .ui-input__field {
    border-color: map.get(theme.$tokens, 'c-danger');
}

.ui-input--invalid .ui-input__field:focus {
    box-shadow: 0 0 0 3px map.get(theme.$tokens, 'c-danger');
}
</style>
