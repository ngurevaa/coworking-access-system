export default {
    meta: {
        type: 'suggestion',
        docs: {
            description: 'Enforce event names in kebab-case for CustomEvent',
            category: 'Stylistic Issues',
        },
        schema: [],
        messages: {
            kebabCase: 'Event names should be in kebab-case.',
        },
    },
    create(context) {
        return {
            NewExpression(node) {
                if (node.callee.name === 'CustomEvent' && node.arguments.length > 0) {
                    const eventName = node.arguments[0];

                    if (
                        eventName.type === 'Literal'
                        && typeof eventName.value === 'string'
                        && !eventName.value.match(/^[a-z]+(-[a-z]+)*$/)
                    ) {
                        context.report({
                            node,
                            messageId: 'kebabCase',
                        });
                    }
                }
            },
        };
    },
};
