<template>
	<div class="flex flex-col h-full overflow-y-auto bg-base-200 border-r border-base-300">
		<div class="p-3">
			<h2 class="text-lg font-semibold">Чаты</h2>
		</div>

		<!-- Chat list -->
		<ul class="p-2 space-y-1">
			<li
				v-for="chat in chats"
				:key="chat.id"
				:class="[
					'relative rounded-lg transition-colors duration-200 cursor-pointer',
					{ 'bg-primary text-primary-content': isSelected(chat) },
					{ 'hover:bg-base-300': !isSelected(chat) },
				]"
				@click="selectChat(chat)">
				<div class="flex items-center justify-between p-2">
					<div class="flex flex-col">
						<span class="font-medium">{{ chat.title }}</span>
						<span class="text-sm opacity-80">{{ chat.preview }}</span>
					</div>

					<div class="dropdown dropdown-bottom dropdown-end" @click.stop>
						<div tabindex="0" role="button" class="btn btn-sm btn-ghost px-1">
							<svg
								xmlns="http://www.w3.org/2000/svg"
								class="h-5 w-5"
								fill="none"
								viewBox="0 0 24 24"
								stroke="currentColor"
								stroke-width="2">
								<path stroke-linecap="round" stroke-linejoin="round" d="M12 6v.01M12 12v.01M12 18v.01" />
							</svg>
						</div>
						<ul
							tabindex="0"
							class="dropdown-content menu bg-base-100 text-base-content rounded-box z-[1] w-40 p-2 shadow">
							<li>
								<a @click.stop="editChat(chat)">Переименовать</a>
							</li>
							<li>
								<a @click.stop="deleteChatClick(chat)" class="text-error">Удалить</a>
							</li>
						</ul>
					</div>
				</div>
			</li>

			<!-- Button to create a new chat -->
			<li class="mt-4">
				<a
					class="flex items-center bg-neutral text-neutral-content hover:bg-neutral-focus transition-colors duration-200 rounded-lg p-2"
					@click="createChat">
					<svg
						xmlns="http://www.w3.org/2000/svg"
						class="h-5 w-5 mr-2"
						fill="none"
						viewBox="0 0 24 24"
						stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
					</svg>
					Новый чат
				</a>
			</li>
		</ul>
	</div>
</template>

<script lang="ts">
	import { computed, defineComponent } from "vue";
	import { useMainStore } from "@/stores/main";
	import { createChat as createChatAPI, deleteChat } from "@/services/chatService";
	import { fetchMessages } from "@/services/messageService";
	import type { Chat } from "@/models/models";

	export default defineComponent({
		name: "ChatList",
		emits: ["return-to-chat"],
		setup(_, { emit }) {
			const mainStore = useMainStore();

			const chats = computed<Chat[]>(() => mainStore.chats);

			const selectChat = async (chat: Chat): Promise<void> => {
				try {
					const messages = await fetchMessages(chat.id);
					if (messages) {
						mainStore.setMessagesForChat(chat.id, messages);
					} else {
						console.warn(`No messages found for chat ID ${chat.id}`);
						mainStore.setMessagesForChat(chat.id, []);
					}
					mainStore.setCurrentChat(chat);
				} catch (error) {
					console.error("Error fetching messages:", error);
				}
				emit("return-to-chat");
			};

			const createChat = async (): Promise<void> => {
				try {
					const chatTitle = `Чат ${mainStore.chats.length + 1}`;
					const response = await createChatAPI(chatTitle);
					if (response) {
						const newChat: Chat = {
							id: response.id,
							title: response.title,
							preview: "",
							messages: [],
						};
						mainStore.addChat(newChat);
						emit("return-to-chat");
					}
				} catch (error) {
					console.error("Error creating chat:", error);
				}
			};

			const editChat = (chat: Chat): void => {
				console.log("Редактирование чата:", chat.id);
			};

			const deleteChatClick = async (chat: Chat): Promise<void> => {
				try {
					await deleteChat(chat.id);
				} catch (error) {
					console.error("Error deleting chat:", error);
				}
			};

			const isSelected = (chat: Chat): boolean => {
				return mainStore.currentChat?.id === chat.id;
			};

			return {
				chats,
				selectChat,
				createChat,
				editChat,
				deleteChatClick,
				isSelected,
			};
		},
	});
</script>

<style scoped></style>
