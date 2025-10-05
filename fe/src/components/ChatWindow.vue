<template>
	<div class="flex flex-col h-full bg-base-200">
		<div ref="messageContainer" class="flex-1 overflow-y-auto p-4">
			<div v-for="(message, index) in currentChat.messages" :key="index" class="mb-4">
				<!-- Messages from user -->
				<div v-if="message.sender === 'user'" class="chat chat-end">
					<div class="chat-header">
						Вы
						<time class="text-xs opacity-50">{{ formatTime(message.created_at) }}</time>
					</div>
					<div class="chat-bubble break-words whitespace-pre-wrap">
						{{ message.text }}
					</div>
				</div>

				<!-- Messages from bot -->
				<div v-else class="chat chat-start" @click="handleBotMessageClick(message)">
					<div class="chat-header">
						Ассистент
						<time class="text-xs opacity-50">{{ formatTime(message.created_at) }}</time>
					</div>
					<div
						class="chat-bubble break-words whitespace-pre-wrap"
						:class="{
							'chat-bubble-primary': !message.diagram,
							'hover:opacity-70 cursor-pointer': message.diagram && !isSelectedDiagramMessage(message),
							'chat-bubble-success': isSelectedDiagramMessage(message),
						}">
						{{ message.text }}
						<span v-if="message.diagram" class="ml-2 text-xs">(диаграмма)</span>
					</div>
				</div>
			</div>
		</div>

		<!-- Input field-->
		<div class="p-4 bg-base-100 border-t border-base-300">
			<div class="flex items-end gap-2 max-w-4xl mx-auto">
				<div class="relative flex-1">
					<textarea
						v-model="newMessage"
						placeholder="Введите сообщение"
						class="textarea textarea-bordered w-full pr-10 bg-base-200 min-h-12"
						style="resize: none; overflow-y: auto; max-height: 200px"
						rows="1"
						maxlength="3000"
						@input="handleInput"
						@keydown="handleKeyDown"></textarea>
					<div class="absolute right-2 bottom-2 text-xs" :class="charCountClass">{{ newMessage.length }}/3000</div>
				</div>
				<button class="btn btn-primary btn-circle" @click="sendMessage" :disabled="isLoading || newMessage.trim() === ''">
					<span v-if="isLoading" class="loading loading-spinner"></span>
					<svg
						v-else
						xmlns="http://www.w3.org/2000/svg"
						class="h-5 w-5"
						fill="none"
						viewBox="0 0 24 24"
						stroke="currentColor">
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M12 19l9 2-9-18-9 18 9-2zm0 0v-8" />
					</svg>
				</button>
			</div>
		</div>
	</div>
</template>

<script lang="ts">
	import { ref, computed, onMounted, watch, nextTick, defineComponent } from "vue";
	import { useMainStore } from "@/stores/main";
	import { sendMessage as sendMessageAPI } from "@/services/messageService";

	export default defineComponent({
		name: "ChatWindow",
		setup() {
			const mainStore = useMainStore();
			const newMessage = ref<string>("");
			const currentChat = computed(() => mainStore.currentChat);
			const isLoading = ref<boolean>(false);
			const MAX_CHARS = 3000;

			const charCountClass = computed(() => {
				const count = newMessage.value.length;
				if (count > MAX_CHARS * 0.9) return "text-error";
				if (count > MAX_CHARS * 0.7) return "text-warning";
				return "text-base-content/50";
			});

			const formatTime = (timestamp?: string) => {
				if (!timestamp) return "";
				const messageDate = new Date(timestamp);
				const now = new Date();

				const diffMs = now.getTime() - messageDate.getTime();
				const diffMins = Math.floor(diffMs / 60000);
				const diffHours = Math.floor(diffMins / 60);
				const diffDays = Math.floor(diffHours / 24);

				if (diffMins < 1) return "Только что";
				if (diffMins < 60) return `${diffMins} мин. назад`;
				if (diffHours < 24) return `${diffHours} ч. назад`;
				if (diffDays === 1) return "Вчера";

				return messageDate.toLocaleDateString();
			};

			const sendMessage = async () => {
				// TODO: if move to another chat, then error comes in this one
				// looks like a solution
				const chat = currentChat.value;

				if (newMessage.value.trim() === "" || !chat || isLoading.value) {
					return;
				}

				if (newMessage.value.length > MAX_CHARS) {
					newMessage.value = newMessage.value.slice(0, MAX_CHARS);
				}

				isLoading.value = true;
				const userText = newMessage.value;

				chat.messages.push({
					sender: "user",
					text: userText,
					created_at: new Date().toISOString(),
				});

				newMessage.value = "";
				resetTextareaHeight();

				try {
					const response = await sendMessageAPI(chat.id, {
						sender: "user",
						text: userText,
					});

					if (response) {
						chat.messages.push({
							id: response.id,
							sender: response.sender,
							text: response.text,
							diagram: response.diagram,
							created_at: response.created_at,
						});

						if (response.diagram) {
							mainStore.setSelectedDiagramMessage(response);
							selectLatestDiagramMessage();
						}
					}
				} catch (error) {
					console.error("Error sending message:", error);
					chat.messages.push({
						sender: "bot",
						text: "Произошла ошибка при отправке сообщения. Пожалуйста, попробуйте снова.",
					});
				} finally {
					isLoading.value = false;
				}
			};

			const resetTextareaHeight = () => {
				const textarea = document.querySelector("textarea");
				if (textarea) textarea.style.height = "auto";
			};

			const handleKeyDown = (event: KeyboardEvent) => {
				if (event.key === "Enter" && !event.shiftKey) {
					event.preventDefault();
					resetTextareaHeight();
					sendMessage();
				}
			};

			const handleInput = (event: Event) => {
				const textarea = event.target as HTMLTextAreaElement;

				if (newMessage.value.length > MAX_CHARS) {
					newMessage.value = newMessage.value.slice(0, MAX_CHARS);
				}

				textarea.style.height = "auto";
				textarea.style.height = `${Math.min(textarea.scrollHeight, 200)}px`;
			};

			const isSelectedDiagramMessage = (message: any) => {
				return mainStore.selectedDiagramMessage === message;
			};

			const handleBotMessageClick = (message: any) => {
				if (message.diagram) {
					mainStore.setSelectedDiagramMessage(message);
				}
			};

			// Automatically select the most recent diagram message when loading a chat
			const selectLatestDiagramMessage = () => {
				if (!currentChat.value?.messages?.length) return;

				const diagramMessages = currentChat.value.messages.filter(msg => msg.diagram);
				if (diagramMessages.length > 0) {
					// Select the most recent diagram message
					mainStore.setSelectedDiagramMessage(diagramMessages[diagramMessages.length - 1]);
				}
			};

			// Watch for changes in current chat and select the latest diagram message
			watch(
				() => currentChat.value?.id,
				() => {
					// Set a small delay to ensure messages are loaded
					setTimeout(selectLatestDiagramMessage, 100);
				}
			);

			// Scroll to the bottom of the chat window when a new message is added
			const messageContainer = ref<HTMLElement | null>(null);
			watch(
				() => currentChat.value.messages.length,
				async () => {
					await nextTick();
					if (messageContainer.value) {
						messageContainer.value.scrollTop = messageContainer.value.scrollHeight;
					}
				}
			);

			onMounted(() => {
				if (messageContainer.value) {
					messageContainer.value.scrollTop = messageContainer.value.scrollHeight;
				}

				selectLatestDiagramMessage();
			});

			return {
				currentChat,
				newMessage,
				sendMessage,
				messageContainer,
				handleKeyDown,
				handleInput,
				isLoading,
				formatTime,
				charCountClass,
				isSelectedDiagramMessage,
				handleBotMessageClick,
			};
		},
	});
</script>

<style scoped></style>
