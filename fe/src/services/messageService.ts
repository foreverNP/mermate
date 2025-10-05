import {
	fetchMessages as apiFetchMessages,
	sendMessage as apiSendMessage,
} from "@/services/mermate_api/api_client_wrapper";
import { formatErrorMessage } from "@/services/utils";
import {
	ERROR_FETCH_MESSAGES,
	ERROR_SEND_MESSAGE,
} from "@/constants/errorMessages";
import type { Message } from "@/models/models";

export async function fetchMessages(chatId: string): Promise<Message[]> {
	try {
		const response = await apiFetchMessages(chatId);
		return (
			response.messages?.map(messageDto => ({
				id: messageDto.id || "",
				sender: messageDto.sender || "",
				text: messageDto.text || "",
				diagram: messageDto.diagram,
				created_at: messageDto.created_at,
			})) || []
		);
	} catch (err) {
		throw new Error(formatErrorMessage(err, ERROR_FETCH_MESSAGES));
	}
}

export async function sendMessage(
	chatId: string,
	messageData: Message
): Promise<Message> {
	try {
		const response = await apiSendMessage(chatId, {
			text: messageData.text,
		});
		return {
			id: response.id || "",
			sender: response.sender || "user",
			text: response.text || "",
			diagram: response.diagram,
			created_at: response.created_at,
		};
	} catch (err) {
		throw new Error(formatErrorMessage(err, ERROR_SEND_MESSAGE));
	}
}
