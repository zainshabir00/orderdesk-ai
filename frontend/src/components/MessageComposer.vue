<template>
    <div class="composer-area">
        <div
            v-if="showSuggestions"
            class="suggestions"
        >
            <button
                type="button"
                @click="$emit('use-prompt', 'Track my latest order')"
            >
                Track an order <b>↗</b>
            </button>
            <button
                type="button"
                @click="$emit('use-prompt', 'How do I start a return?')"
            >
                Returns <b>↗</b>
            </button>
            <button
                type="button"
                @click="$emit('use-prompt', 'Do you have this item in stock?')"
            >
                Product info <b>↗</b>
            </button>
        </div>

        <form
            class="composer"
            @submit.prevent="$emit('send')"
        >
            <input
                v-model="input"
                type="text"
                placeholder="Ask about an order, product, or return…"
                :disabled="loading"
                aria-label="Message OrderDesk"
            />
            <button
                class="send-button"
                type="submit"
                :disabled="loading || !input.trim()"
                aria-label="Send message"
            >
                <svg
                    viewBox="0 0 24 24"
                    aria-hidden="true"
                >
                    <path d="M5 12h14M13 6l6 6-6 6" />
                </svg>
            </button>
        </form>

        <div class="composer-foot">
            <span>Verify important order details.</span>
        </div>
    </div>
</template>

<script setup lang="ts">
defineProps<{
    loading: boolean;
    showSuggestions: boolean;
}>();

const input = defineModel<string>({ required: true });

defineEmits<{
    send: [];
    'use-prompt': [prompt: string];
}>();
</script>
