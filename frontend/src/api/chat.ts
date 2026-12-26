import config from '@/config/app';
import type { ChatMessage, MessageResponse } from '@/types/chat';

export async function sendChatMessage(messages: ChatMessage[]): Promise<MessageResponse> {
    try {
        const response = await fetch(`${config.API_BASE_URL}${config.API.CHAT}`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                messages: messages.map(({ role, text }) => ({
                    role,
                    text,
                })),
            }),
        });

        return await response.json() as MessageResponse;
    } catch (error) {
        console.error('Error sending chat message:', error);
        throw error;
    }
}
