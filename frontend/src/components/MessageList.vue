<template>
    <div
        ref="messageContainer"
        class="messages-scroll"
    >
        <div
            v-for="message in messages"
            :key="message.id"
            class="message-row"
            :class="{
                'from-user': isUserMessage(message.role),
                'from-assistant': isAssistantMessage(message.role),
            }"
        >
            <span
                v-if="isAssistantMessage(message.role)"
                class="message-avatar"
            >
                <svg
                    viewBox="0 0 32 32"
                    aria-hidden="true"
                >
                    <path d="M16 4.5 18.8 13 27.5 16l-8.7 3L16 27.5 13.1 19 4.5 16l8.6-3L16 4.5Z" />
                </svg>
            </span>
            <div class="message-content">
                <div
                    v-if="isAssistantMessage(message.role)"
                    class="message-author"
                >
                    ORDERDESK
                </div>
                <div
                    class="bubble"
                    :class="{
                        'user-bubble': isUserMessage(message.role),
                        'assistant-bubble': isAssistantMessage(message.role),
                    }"
                >
                    {{ message.text }}
                </div>
            </div>
        </div>

        <div
            v-if="loading"
            class="message-row from-assistant"
        >
            <span class="message-avatar">
                <svg
                    viewBox="0 0 32 32"
                    aria-hidden="true"
                >
                    <path
                        d="M16 4.5 18.8 13 27.5 16l-8.7 3L16 27.5 13.1 19 4.5 16l8.6-3L16 4.5Z"
                    />
                </svg>
            </span>
            <div class="message-content">
                <div class="message-author">ORDERDESK</div>
                <div class="bubble assistant-bubble typing">
                    <i />
                    <i />
                    <i />
                </div>
            </div>
        </div>

        <div
            v-if="error"
            class="error-notice"
        >
            {{ error }}
        </div>
    </div>
</template>

<script setup lang="ts">
import { nextTick, ref } from 'vue';
import type { ChatMessage } from '@/types/chat';
import { MessageRole } from '@/enums/chat';

defineProps<{
    messages: ChatMessage[];
    loading: boolean;
    error: string;
}>();

const messageContainer = ref<HTMLElement | null>(null);

async function scrollToBottom() {
    await nextTick();

    if (messageContainer.value) {
        messageContainer.value.scrollTop = messageContainer.value.scrollHeight;
    }
}

function isUserMessage(role: MessageRole): boolean {
    return role === MessageRole.USER;
}

function isAssistantMessage(role: MessageRole): boolean {
    return role === MessageRole.ASSISTANT;
}

defineExpose({ scrollToBottom });
</script>
