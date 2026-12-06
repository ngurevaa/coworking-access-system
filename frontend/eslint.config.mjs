import eslintPluginVue from 'eslint-plugin-vue';

import vueEslintParser from 'vue-eslint-parser';

import tsParser from '@typescript-eslint/parser';
import { globalIgnores } from 'eslint/config';

export default [
    globalIgnores(['dist/', 'node_modules/']),
    {
        files: ['src/**/*.vue'],
        languageOptions: {
            parser: vueEslintParser,
            parserOptions: {
                ecmaVersion: 'latest',
                sourceType: 'module',
                parser: tsParser,
            },
        },
        plugins: {
            vue: eslintPluginVue,
        },
        rules: {
            'vue/html-indent': ['warn', 4, {
                attribute: 1,
                alignAttributesVertically: true,
            }],
            'vue/html-quotes': ['error', 'double', { avoidEscape: false }],
            'vue/padding-line-between-blocks': 'warn',
            'vue/v-bind-style': ['warn', 'shorthand', {
                sameNameShorthand: 'never',
            }],
            'vue/component-name-in-template-casing': ['error', 'PascalCase', {
                registeredComponentsOnly: false,
                ignores: ['sed-icon'],
            }],
            'vue/custom-event-name-casing': ['error', 'kebab-case'],
            'vue/v-on-event-hyphenation': ['error', 'always', {
                ignore: ['update:modelValue'],
            }],
            'vue/match-component-file-name': ['error', {
                extensions: ['vue'],
                shouldMatchCase: true,
            }],
            'vue/require-name-property': 'warn',
            'vue/prefer-true-attribute-shorthand': 'warn',
            'vue/prefer-separate-static-class': 'warn',

            'vue/no-unused-emit-declarations': 'warn',
            'vue/no-unused-refs': 'error',
            'vue/no-use-v-else-with-v-for': 'error',
            'vue/no-useless-mustaches': 'warn',
            'vue/no-root-v-if': 'warn',
            'vue/no-v-for-template-key-on-child': 'warn',
            'vue/require-explicit-emits': 'warn',
            'vue/valid-define-emits': ['error'],
            'vue/define-emits-declaration': ['error', 'type-literal'],
            'vue/valid-define-props': ['error'],
            'vue/define-props-declaration': ['error', 'type-based'],
            'vue/define-props-destructuring': ['error', {
                destructure: 'only-when-assigned',
            }],

            'vue/no-deprecated-data-object-declaration': 'error',
            'vue/no-deprecated-filter': 'error',
            'vue/no-deprecated-functional-template': 'error',
            'vue/no-deprecated-inline-template': 'error',
            'vue/no-deprecated-props-default-this': 'error',
            'vue/no-deprecated-scope-attribute': 'error',
            'vue/no-deprecated-slot-attribute': 'error',
            'vue/no-deprecated-slot-scope-attribute': 'error',

            'vue/no-v-html': 'off',
            'vue/no-multiple-template-root': 'off',
            'vue/comment-directive': 'off',
            'vue/no-v-for-template-key': 'off',
            'vue/attributes-order': ['warn', {
                order: [
                    'DEFINITION',
                    'LIST_RENDERING',
                    'CONDITIONALS',
                    'RENDER_MODIFIERS',
                    'GLOBAL',
                    ['UNIQUE', 'SLOT'],
                    'TWO_WAY_BINDING',
                    'OTHER_DIRECTIVES',
                    'OTHER_ATTR',
                    'EVENTS',
                    'CONTENT',
                ],
            }],
            'vue/component-api-style': ['error', ['script-setup']],
            'vue/html-self-closing': ['warn', {
                html: { void: 'never', normal: 'never', component: 'always' },
            }],
        },
    },
];
