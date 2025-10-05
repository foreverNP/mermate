import { defineStore } from "pinia";
import type { User, Chat, Message, UserSettings, TokenData } from "../models/models";

type MainState = {
	user: User | null;
	chats: Chat[];
	currentChat: Chat;
	settings: UserSettings;
	tokens: TokenData | null;
	selectedDiagramMessage: Message | null;
};

export const useMainStore = defineStore("main", {
	state: (): MainState => {
		return {
			user: null,
			chats: [],
			currentChat: {
				id: "",
				title: "",
				preview: "",
				messages: [],
			},
			settings: {
				theme: "light",
				language_id: "ru",
			},
			tokens: null,
			selectedDiagramMessage: null,
		};
	},
	actions: {
		initSettings() {
			const savedTheme = localStorage.getItem("selectedTheme");
			if (savedTheme) {
				this.settings.theme = savedTheme;
				this.applyTheme(savedTheme);
			} else {
				this.applyTheme(this.settings.theme);
			}

			const savedLanguage = localStorage.getItem("language");
			if (savedLanguage) {
				this.settings.language_id = savedLanguage;
			}

			const savedTokens = localStorage.getItem("userTokens");
			if (savedTokens) {
				this.tokens = JSON.parse(savedTokens);
			}
		},

		applyTheme(theme: string) {
			document.documentElement.setAttribute("data-theme", theme);
		},

		login(userData: User) {
			this.user = userData;
		},

		logout() {
			this.user = null;
			this.chats = [];
			this.currentChat = {
				id: "",
				title: "",
				preview: "",
				messages: [],
			};

			this.tokens = null;
			localStorage.removeItem("userTokens");
			localStorage.removeItem("selectedTheme");
			localStorage.removeItem("language");
		},

		addChat(chat: Chat) {
			this.chats.push(chat);
			this.setCurrentChat(chat);
		},

		removeChat(chatId: string) {
			const index = this.chats.findIndex(chat => chat.id === chatId);
			if (index !== -1) {
				this.chats.splice(index, 1);

				if (this.currentChat && this.currentChat.id === chatId) {
					this.currentChat = {
						id: "",
						title: "",
						preview: "",
						messages: [],
					};
				}
			}
		},

		setCurrentChat(chat: Chat) {
			this.currentChat = chat;
		},

		setMessagesForChat(chatId: string, messages: Message[]) {
			const chatIndex = this.chats.findIndex(chat => chat.id === chatId);
			if (chatIndex !== -1) {
				this.chats[chatIndex].messages = messages;

				// Update preview if there are messages
				if (messages.length > 0) {
					this.chats[chatIndex].preview =
						messages[messages.length - 1].text.substring(0, 50) +
						(messages[messages.length - 1].text.length > 50 ? "..." : "");
				}
			}
		},

		updateSettings(newSettings: Partial<UserSettings>) {
			this.settings = { ...this.settings, ...newSettings };

			if (newSettings.theme) {
				this.applyTheme(newSettings.theme);
				localStorage.setItem("selectedTheme", newSettings.theme);
			}

			if (newSettings.language_id) {
				localStorage.setItem("language", newSettings.language_id);
			}
		},

		setTokens(tokenData: TokenData | null) {
			this.tokens = tokenData;

			if (tokenData) {
				localStorage.setItem("userTokens", JSON.stringify(tokenData));
			} else {
				localStorage.removeItem("userTokens");
			}
		},

		setChats(chats: Chat[]) {
			this.chats = chats;
		},

		setSelectedDiagramMessage(message: Message | null) {
			this.selectedDiagramMessage = message;
		},
	},
});
