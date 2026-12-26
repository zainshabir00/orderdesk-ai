<template>
    <div class="workspace">
        <AppSidebar @new-chat="conversation?.startNewChat()" />

        <main class="main-panel">
            <AppTopbar />
            <ChatConversation ref="conversation" />
        </main>
    </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import AppSidebar from '@/components/AppSidebar.vue';
import AppTopbar from '@/components/AppTopbar.vue';
import ChatConversation from '@/components/ChatConversation.vue';

const conversation = ref<InstanceType<typeof ChatConversation> | null>(null);
</script>
