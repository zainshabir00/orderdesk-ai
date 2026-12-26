### Code format rules
1. When a tag has multiple props, events, or attributes, put each on a new line and put the opening and closing tag brackets on their own lines. When a tag has only one prop, event, or attribute, keep it on one line, for example:
```
<a href="#">
```
For multiple attributes, use this format:
```
<a
    class="brand"
    href="#home"
    aria-label="OrderDesk home"
    @click="myMethod"
>
    Home
</a>
```
2. In objects/arrays, every item should be in new line, see example
```
const messages = ref<Message[]>([
    {
        id: 1,
        role: 'assistant',
        text: 'Assalam-o-Alaikum! Main OrderDesk AI hoon. Apna sawal poochein.',
    },
]);
```
3. Code should have proper spacing, see example
```
// Don't
async function scrollToBottom() {
    await nextTick();
    if (chatContainer.value) chatContainer.value.scrollTop = chatContainer.value.scrollHeight;
}

// Do
async function scrollToBottom() {
    await nextTick();

    if (chatContainer.value) {
        chatContainer.value.scrollTop = chatContainer.value.scrollHeight;
    }
}
```
4. Do not use if/else without curly brackets
```
// Don't
if (chatContainer.value) chatContainer.value.scrollTop = chatContainer.value.scrollHeight;

// Do
if (chatContainer.value) {
    chatContainer.value.scrollTop = chatContainer.value.scrollHeight;
}
```
5. Ternary operator code should be in new lines
```
// Don't
errorMsg.value = err instanceof Error ? err.message : 'Request fail ho gayi';

// Do
errorMsg.value = err instanceof Error
    ? err.message
    : 'Request fail ho gayi';
```
6. Use blank lines to separate logical groups. Keep consecutive assignments together without blank lines, and keep consecutive method calls together without blank lines.
```
// Don't
const text = input.value.trim();

if (!text || loading.value) {
    return;
}

errorMsg.value = '';

input.value = '';

messages.value.push({
    id: Date.now(),
    role: 'user',
    text,
});

// Do
const text = input.value.trim();

if (!text || loading.value) {
    return;
}

errorMsg.value = '';
input.value = '';

messages.value.push({
    id: Date.now(),
    role: 'user',
    text,
});
```
7. In Vue `<script>` blocks, keep top-level code flush-left. Use four spaces only for nested code.
```
<script setup lang="ts">
import { ref } from 'vue';

const count = ref(0);

function increment() {
    count.value += 1;
}
</script>
```
