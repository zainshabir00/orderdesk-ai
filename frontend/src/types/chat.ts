import type { MessageRole } from "@/enums/chat";

export interface MessageResponse {
    reply?: string;
}

export interface ChatMessage {
    id: number;
    role: MessageRole;
    text: string;
};
