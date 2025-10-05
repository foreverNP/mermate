<template>
	<div class="flex flex-col h-screen">
		<!-- Navbar -->
		<div class="navbar bg-neutral text-neutral-content">
			<div class="flex-1">
				<a class="btn btn-ghost text-xl">
					{{ constants.NAVBAR_TITLE }}
				</a>
			</div>
			<div class="flex-none">
				<button class="btn btn-square btn-ghost" :aria-label="constants.SETTINGS_LABEL" @click="openSettings">
					<svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573z" />
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
					</svg>
				</button>
			</div>
		</div>

		<div class="flex flex-1 overflow-hidden">
			<aside class="w-1/3 h-full bg-base-100 shadow-md overflow-hidden">
				<Sidebar />
			</aside>

			<main class="flex-1 flex flex-col overflow-hidden">
				<DiagramWindow class="flex-1" />
			</main>
		</div>

		<Settings v-if="isSettingsOpen" @close="closeSettings" />
	</div>
</template>

<script lang="ts">
	import { defineComponent, ref, onMounted } from "vue";
	import { useMainStore } from "@/stores/main";
	import { fetchUserProfile, fetchUserSettings } from "@/services/userService";
	import { fetchChats } from "@/services/chatService";
	import Settings from "@/components/Settings.vue";
	import Sidebar from "@/components/Sidebar.vue";
	import DiagramWindow from "@/components/DiagramWindow.vue";
	import { MAIN_VIEW_STRINGS as strings } from "@/constants/strings";
	import { logout } from "@/services/authService";

	export default defineComponent({
		name: "MainView",
		components: {
			Settings,
			Sidebar,
			DiagramWindow,
		},
		setup() {
			const mainStore = useMainStore();
			const isSettingsOpen = ref<boolean>(false);

			const openSettings = () => {
				isSettingsOpen.value = true;
			};
			const closeSettings = () => {
				isSettingsOpen.value = false;
			};

			const loadUserData = async () => {
				try {
					// Data hydration
					await Promise.all([fetchUserProfile(), fetchUserSettings(), fetchChats()]);
				} catch (error: any) {
					await logout();
					console.error(strings.LOAD_USER_ERROR, error);
				}
			};

			onMounted(() => {
				loadUserData();
			});

			return {
				isSettingsOpen,
				openSettings,
				closeSettings,
				constants: strings,
			};
		},
	});
</script>

<style scoped></style>
