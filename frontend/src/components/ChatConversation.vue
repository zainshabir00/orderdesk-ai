<template>
    <section class="conversation-shell">
        <AssistantHeader />

        <MessageList
            ref="messageList"
            :messages="messages"
            :loading="loading"
            :error="errorMsg"
        />

        <MessageComposer
            v-model="input"
            :loading="loading"
            :show-suggestions="messages.length === 1"
            @send="handleSend"
            @use-prompt="usePrompt"
        />
    </section>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { sendChatMessage } from '@/api/chat';
import AssistantHeader from '@/components/AssistantHeader.vue';
import MessageComposer from '@/components/MessageComposer.vue';
import MessageList from '@/components/MessageList.vue';
import type { ChatMessage } from '@/types/chat';
import { MessageRole } from '@/enums/chat';

const initialMessage: ChatMessage = {
    id: 1,
    role: MessageRole.ASSISTANT,
    text: 'Assalam-o-Alaikum! Main OrderDesk AI hoon. Apna sawal poochein.',
};

const input = ref('');
const loading = ref(false);
const errorMsg = ref('');
const messages = ref<ChatMessage[]>([ initialMessage ]);
const messageList = ref<InstanceType<typeof MessageList> | null>(null);

function startNewChat() {
    messages.value = [ initialMessage ];
    errorMsg.value = '';
    input.value = '';
}

function usePrompt(prompt: string) {
    input.value = prompt;
}

async function handleSend() {
    const text = input.value.trim();

    if (!text || loading.value) {
        return;
    }

    errorMsg.value = '';
    messages.value.push({
        id: Date.now(),
        role: MessageRole.USER,
        text,
    });
    input.value = '';
    loading.value = true;

    await messageList.value?.scrollToBottom();

    try {
        const response = await sendChatMessage(
            messages.value.filter((message) => message.id !== initialMessage.id),
        );

        messages.value.push({
            id: Date.now() + 1,
            role: MessageRole.ASSISTANT,
            text: response.reply || '(Empty reply)',
        });
    } catch (err) {
        errorMsg.value = err instanceof Error
            ? err.message
            : 'Request fail ho gayi';
    } finally {
        loading.value = false;
    }
}

defineExpose({ startNewChat });
</script>
