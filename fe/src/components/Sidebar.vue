<template>
	<div class="flex flex-col h-full overflow-hidden">
		<ChatList v-if="isListView" class="flex-1" @return-to-chat="goToChatWindow" />

		<div v-else class="flex flex-col h-full">
			<div class="p-2 bg-base-200">
				<button class="btn btn-sm btn-ghost text-primary" @click="goBackToList">Назад к списку чатов</button>
			</div>

			<div class="flex-1 overflow-hidden">
				<ChatWindow />
			</div>
		</div>
	</div>
</template>

<script lang="ts">
	import { ref, computed, defineComponent } from "vue";
	import { useMainStore } from "@/stores/main";
	import ChatList from "@/components/ChatList.vue";
	import ChatWindow from "@/components/ChatWindow.vue";

	export default defineComponent({
		name: "Sidebar",
		components: {
			ChatList,
			ChatWindow,
		},
		setup() {
			const mainStore = useMainStore();
			const currentChat = computed(() => mainStore.currentChat);

			const isListView = ref<boolean>(true);

			const goBackToList = (): void => {
				isListView.value = true;
			};

			const goToChatWindow = (): void => {
				isListView.value = false;
			};

			return {
				currentChat,
				isListView,
				goBackToList,
				goToChatWindow,
			};
		},
	});
</script>

<style scoped></style>
