<template>
	<Teleport to="body">
		<div class="modal modal-open">
			<div class="modal-box w-6/12 max-w-5xl max-h-[80vh] relative">
				<button class="btn btn-sm btn-circle absolute right-2 top-2" aria-label="Закрыть" @click="$emit('close')">
					✕
				</button>
				<div class="flex flex-col">
					<h2 class="text-2xl font-bold mb-4">Настройки</h2>

					<!-- Profile Information -->
					<div class="card bg-base-200 shadow-sm mb-6 p-4">
						<h3 class="text-xl font-semibold mb-2">Профиль</h3>
						<div v-if="mainStore.user" class="space-y-2">
							<div class="flex items-center">
								<div class="avatar avatar-placeholder mr-3">
									<div class="bg-neutral text-neutral-content rounded-full w-12">
										<span>{{ mainStore.user.email.charAt(0).toUpperCase() }}</span>
									</div>
								</div>
								<div>
									<p>
										<span class="font-medium">Email:</span>
										{{ mainStore.user.email }}
									</p>
									<p v-if="mainStore.user.created_at">
										<span class="font-medium">Дата регистрации:</span>
										{{ formatDate(mainStore.user.created_at) }}
									</p>
								</div>
							</div>
							<button class="btn btn-error btn-sm mt-2" @click="showLogoutConfirm = true">
								<svg
									xmlns="http://www.w3.org/2000/svg"
									class="h-4 w-4 mr-1"
									fill="none"
									viewBox="0 0 24 24"
									stroke="currentColor">
									<path
										stroke-linecap="round"
										stroke-linejoin="round"
										stroke-width="2"
										d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
								</svg>
								Выйти
							</button>
						</div>
					</div>

					<!-- Visual Theme Selector -->
					<div class="mb-6">
						<h3 class="text-xl font-semibold mb-3">Выберите тему</h3>
						<div class="grid grid-cols-1 md:grid-cols-2 gap-3 max-h-50 overflow-y-auto p-2">
							<div
								v-for="theme in themeList"
								:key="theme"
								class="theme-card rounded-lg cursor-pointer overflow-hidden"
								:class="{ 'border-4 border-primary': mainStore.settings.theme === theme }"
								@click="toggleTheme(theme)">
								<!-- Apply the theme to the parent div -->
								<div :data-theme="theme" class="bg-base-100 p-4">
									<div class="flex justify-between items-center">
										<span class="font-medium text-base-content">{{ theme }}</span>
										<div class="flex space-x-1">
											<div class="w-4 h-8 rounded-full bg-primary"></div>
											<div class="w-4 h-8 rounded-full bg-secondary"></div>
											<div class="w-4 h-8 rounded-full bg-accent"></div>
											<div class="w-4 h-8 rounded-full bg-neutral"></div>
										</div>
									</div>
									<!-- Add a color palette showcase -->
									<div class="grid grid-cols-5 gap-1 mt-2">
										<div class="h-2 rounded bg-base-100"></div>
										<div class="h-2 rounded bg-base-200"></div>
										<div class="h-2 rounded bg-base-300"></div>
										<div class="h-2 rounded bg-base-content opacity-30"></div>
										<div class="h-2 rounded bg-base-content"></div>
									</div>
								</div>
							</div>
						</div>
					</div>

					<!-- Language Selector -->
					<div class="form-control mt-4">
						<h3 class="text-xl font-semibold mb-3">Язык интерфейса</h3>
						<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
							<div
								v-for="lang in languages"
								:key="lang.language_id"
								class="card bg-base-100 cursor-pointer hover:bg-base-200 transition-colors"
								:class="{ 'border-2 border-primary': mainStore.settings.language_id === lang.language_id }"
								@click="selectLanguage(lang.language_id)">
								<div class="card-body p-4">
									<h4 class="font-medium">{{ lang.name }}</h4>
								</div>
							</div>
						</div>
					</div>
				</div>
			</div>

			<div class="modal-backdrop" @click="$emit('close')"></div>
		</div>

		<!-- Logout Confirmation Modal -->
		<div class="modal" :class="{ 'modal-open': showLogoutConfirm }">
			<div class="modal-box">
				<h3 class="font-bold text-lg">Подтверждение</h3>
				<p class="py-4">Вы действительно хотите выйти?</p>
				<div class="modal-action">
					<button class="btn" @click="showLogoutConfirm = false">Отмена</button>
					<button class="btn btn-error" @click="handleLogout">Выйти</button>
				</div>
			</div>
			<div class="modal-backdrop" @click="showLogoutConfirm = false"></div>
		</div>
	</Teleport>
</template>

<script lang="ts">
	import { ref, defineComponent } from "vue";
	import { useMainStore } from "@/stores/main";
	import { languages, themeList as themeListConst } from "@/constants/profileSettings";
	import { updateUserSettings } from "@/services/userService";
	import { logout } from "@/services/authService";

	export default defineComponent({
		name: "SettingsModal",
		emits: ["close"],
		setup(props, { emit }) {
			const mainStore = useMainStore();
			const themeList = ref<string[]>(themeListConst);
			const showLogoutConfirm = ref(false);

			const toggleTheme = async (theme: string): Promise<void> => {
				try {
					await updateUserSettings({
						theme,
						language_id: mainStore.settings.language_id,
					});
					mainStore.updateSettings({ theme });
				} catch (error) {
					console.error("Error updating theme:", error);
				}
			};

			const selectLanguage = async (language_id: string): Promise<void> => {
				try {
					await updateUserSettings({
						theme: mainStore.settings.theme,
						language_id,
					});
					mainStore.updateSettings({ language_id });
				} catch (error) {
					console.error("Error updating language:", error);
				}
			};

			const handleLogout = async (): Promise<void> => {
				try {
					await logout();
					emit("close");
				} catch (error) {
					console.error("Error during logout:", error);
				}
			};

			const formatDate = (dateString: string): string => {
				if (!dateString) return "";
				const date = new Date(dateString);
				return date.toLocaleDateString("ru-RU", {
					year: "numeric",
					month: "long",
					day: "numeric",
				});
			};

			return {
				languages,
				toggleTheme,
				themeList,
				mainStore,
				handleLogout,
				formatDate,
				selectLanguage,
				showLogoutConfirm,
			};
		},
	});
</script>

<style scoped>
	.theme-card {
		transition: all 0.2s ease;
		border: 4px solid transparent;
	}

	.theme-card:hover {
		transform: translateY(-2px);
		box-shadow:
			0 10px 15px -3px rgba(0, 0, 0, 0.1),
			0 4px 6px -2px rgba(0, 0, 0, 0.05);
	}
</style>
