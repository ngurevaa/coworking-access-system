export default {
    meta: {
        type: 'layout',
        fixable: 'code',
        docs: {
            description: 'Sets the maximum number of imported variables that require line wrapping between them.',
        },
    },
    create(context) {
        return {
            ImportDeclaration(node) {
                const specifiers = node.specifiers.filter(specifier => specifier.type === 'ImportSpecifier');

                if (specifiers.length < 2) {
                    return;
                }

                const { sourceCode } = context;

                for (let index = 1; index < specifiers.length; index += 1) {
                    const lastTokenOfPreviousProperty = sourceCode.getLastToken(specifiers[index - 1]);
                    const firstTokenOfCurrentProperty = sourceCode.getFirstToken(specifiers[index]);

                    if (lastTokenOfPreviousProperty.loc.end.line === firstTokenOfCurrentProperty.loc.start.line) {
                        context.report({
                            node,
                            loc: firstTokenOfCurrentProperty.loc,
                            message: 'Each import variable should starts with a new line',
                            fix(fixer) {
                                const comma = sourceCode.getTokenBefore(firstTokenOfCurrentProperty);
                                const rangeAfterComma = [comma.range[1], firstTokenOfCurrentProperty.range[0]];

                                if (sourceCode.text.slice(rangeAfterComma[0], rangeAfterComma[1]).trim()) {
                                    return null;
                                }

                                return fixer.replaceTextRange(rangeAfterComma, '\n');
                            },
                        });
                    }
                }
            },
        };
    },
};
