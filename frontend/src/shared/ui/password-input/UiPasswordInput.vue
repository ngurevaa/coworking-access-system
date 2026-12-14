<template>
    <UiInput
        v-model="model"
        :label="label"
        :type="isVisible ? 'text' : 'password'"
        :error="error"
        :hint="hint"
        :disabled="disabled"
        v-bind="$attrs"
    >
        <template #suffix>
            <button
                type="button"
                class="ui-password-input__toggle"
                :aria-label="isVisible ? 'Скрыть пароль' : 'Показать пароль'"
                :aria-pressed="isVisible"
                :disabled="disabled"
                @click="isVisible = !isVisible"
            >
                {{ isVisible ? 'Скрыть' : 'Показать' }}
            </button>
        </template>
    </UiInput>
</template>

<script setup lang="ts">
import { ref } from 'vue';

import { UiInput } from '../input';

defineOptions({
    name: 'UiPasswordInput',
    inheritAttrs: false,
});

interface IProps {
    label: string;
    error?: string;
    hint?: string;
    disabled?: boolean;
}

const {
    label,
    error = '',
    hint = '',
    disabled = false,
} = defineProps<IProps>();

const model = defineModel<string>({ default: '' });

const isVisible = ref(false);
</script>

<style scoped lang="scss">
@use 'sass:map';
@use '@/shared/styles/tokens.scss' as theme;

.ui-password-input__toggle {
    cursor: pointer;

    display: inline-flex;
    align-items: center;
    justify-content: center;

    height: 40px;
    padding-inline: 8px;
    border: 0;
    border-radius: map.get(theme.$tokens, 'radius-s');

    color: map.get(theme.$tokens, 'c-text-muted');
    font-size: 13px;

    background: transparent;
}

.ui-password-input__toggle:hover:not(:disabled) {
    color: map.get(theme.$tokens, 'c-text');
}

.ui-password-input__toggle:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px map.get(theme.$tokens, 'c-focus-ring');
}
</style>
