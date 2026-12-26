<template>
    <aside class="sidebar">
        <a
            class="brand"
            href="#home"
            aria-label="OrderDesk home"
        >
            <span class="brand-mark">
                <svg
                    viewBox="0 0 32 32"
                    aria-hidden="true"
                >
                    <path d="M7 9.5 16 5l9 4.5v13L16 27l-9-4.5v-13Z" />
                    <path d="m7.5 9.8 8.5 4.4 8.5-4.4M16 14.2V26" />
                </svg>
            </span>
            <span class="brand-name">
                order<span>desk</span><small>COMMERCE SUPPORT</small>
            </span>
        </a>

        <button
            class="new-chat"
            type="button"
            @click="$emit('new-chat')"
        >
            <span>＋</span> New conversation <kbd>⌘ K</kbd>
        </button>

        <div class="sidebar-caption">
            <span class="sidebar-line" />
            <span>YOUR COMMERCE, IN GOOD HANDS</span>
            <span class="sidebar-line" />
        </div>
    </aside>
</template>

<script setup lang="ts">
defineEmits<{
    'new-chat': [];
}>();
</script>
