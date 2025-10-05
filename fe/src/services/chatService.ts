import {
	fetchChats as apiFetchChats,
	createChat as apiCreateChat,
	deleteChat as apiDeleteChat,
} from "@/services/mermate_api/api_client_wrapper";
import { formatErrorMessage } from "@/services/utils";
import { ERROR_FETCH_CHATS, ERROR_CREATE_CHAT, ERROR_DELETE_CHAT } from "@/constants/errorMessages";
import type { Chat } from "@/models/models";
import { useMainStore } from "@/stores/main";

export async function fetchChats(): Promise<Chat[]> {
	try {
		const response = await apiFetchChats();
		const chats =
			response.chats?.map(chatDto => ({
				id: chatDto.id || "",
				title: chatDto.title || "",
				preview: "",
				messages: [],
				created_at: chatDto.created_at,
				updated_at: chatDto.updated_at,
			})) || [];

		const mainStore = useMainStore();
		mainStore.setChats(chats);

		return chats;
	} catch (err) {
		throw new Error(formatErrorMessage(err, ERROR_FETCH_CHATS));
	}
}

export async function createChat(chatTitle: string): Promise<Chat> {
	try {
		const response = await apiCreateChat({
			title: chatTitle,
		});
		return {
			id: response.id || "",
			title: response.title || "",
			preview: "",
			messages: [],
			created_at: response.created_at,
			updated_at: response.updated_at,
		};
	} catch (err) {
		throw new Error(formatErrorMessage(err, ERROR_CREATE_CHAT));
	}
}

export async function deleteChat(chatId: string): Promise<void> {
	try {
		const response = await apiDeleteChat(chatId);

		const mainStore = useMainStore();
		mainStore.removeChat(chatId);

		return;
	} catch (err) {
		throw new Error(formatErrorMessage(err, ERROR_DELETE_CHAT));
	}
}
