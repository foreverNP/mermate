<template>
	<div>
		<div v-if="errorMessage" class="fixed top-4 right-4 alert alert-error w-auto max-w-sm" role="alert">
			<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="h-4 w-4 opacity-70">
				<path
					fill-rule="evenodd"
					d="M14 6a4 4 0 0 1-4.899 3.899l-1.955 1.955a.5.5 0 0 1-.353.146H5v1.5a.5.5 0 0 1-.5.5h-2a.5.5 0 0 1-.5-.5v-2.293a.5.5 0 0 1 .146-.353l3.955-3.955A4 4 0 1 1 14 6Zm-4-2a.75.75 0 0 0 0 1.5.5.5 0 0 1 .5.5.75.75 0 0 0 1.5 0 2 2 0 0 0-2-2Z"
					clip-rule="evenodd" />
			</svg>
			<span>{{ errorMessage }}</span>
		</div>

		<div v-if="successMessage" class="fixed top-4 right-4 alert alert-success w-auto max-w-sm" role="alert">
			<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="h-4 w-4 opacity-70">
				<path
					fill-rule="evenodd"
					d="M14 6a4 4 0 0 1-4.899 3.899l-1.955 1.955a.5.5 0 0 1-.353.146H5v1.5a.5.5 0 0 1-.5.5h-2a.5.5 0 0 1-.5-.5v-2.293a.5.5 0 0 1 .146-.353l3.955-3.955A4 4 0 1 1 14 6Zm-4-2a.75.75 0 0 0 0 1.5.5.5 0 0 1 .5.5.75.75 0 0 0 1.5 0 2 2 0 0 0-2-2Z"
					clip-rule="evenodd" />
			</svg>
			<span>{{ successMessage }}</span>
		</div>

		<div class="flex min-h-screen items-center justify-center">
			<div class="card w-full max-w-sm bg-base-100 shadow-xl">
				<div class="card-body">
					<h2 class="card-title">
						{{ isRegister ? constants.REGISTER_TITLE : constants.LOGIN_TITLE }}
					</h2>

					<form ref="loginForm" class="flex flex-col gap-4 mt-4" @submit.prevent="handleSubmit">
						<div>
							<label class="input flex items-center gap-2" :class="{ 'input-error': usernameError }">
								<svg
									xmlns="http://www.w3.org/2000/svg"
									viewBox="0 0 16 16"
									fill="currentColor"
									class="h-4 w-4 opacity-70">
									<path
										d="M8 8a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM12.735 14c.618 0 1.093-.561.872-1.139a6.002 6.002 0 0 0-11.215 0c-.22.578.254 1.139.872 1.139h9.47Z" />
								</svg>
								<input
									v-model="username"
									class="grow"
									type="text"
									:placeholder="constants.USERNAME_PLACEHOLDER"
									required
									@blur="validateUsername" />
							</label>
							<div v-if="usernameError" class="text-error text-sm mt-1">
								{{ usernameError }}
							</div>
						</div>

						<div>
							<label class="input flex items-center gap-2" :class="{ 'input-error': passwordError }">
								<svg
									xmlns="http://www.w3.org/2000/svg"
									viewBox="0 0 16 16"
									fill="currentColor"
									class="h-4 w-4 opacity-70">
									<path
										fill-rule="evenodd"
										d="M14 6a4 4 0 0 1-4.899 3.899l-1.955 1.955a.5.5 0 0 1-.353.146H5v1.5a.5.5 0 0 1-.5.5h-2a.5.5 0 0 1-.5-.5v-2.293a.5.5 0 0 1 .146-.353l3.955-3.955A4 4 0 1 1 14 6Zm-4-2a.75.75 0 0 0 0 1.5.5.5 0 0 1 .5.5.75.75 0 0 0 1.5 0 2 2 0 0 0-2-2Z"
										clip-rule="evenodd" />
								</svg>
								<input
									v-model="password"
									class="grow"
									type="password"
									:placeholder="constants.PASSWORD_PLACEHOLDER"
									required
									@blur="validatePassword" />
							</label>
							<div v-if="passwordError" class="text-error text-sm mt-1">
								{{ passwordError }}
							</div>
						</div>

						<button type="submit" class="btn btn-primary w-full mt-4">
							<span v-if="isLoading" class="loading loading-spinner loading-sm" />
							<span v-else>
								{{ isRegister ? constants.REGISTER_BUTTON : constants.LOGIN_BUTTON }}
							</span>
						</button>
					</form>
					<button class="btn btn-link mt-4" @click="toggleRegister">
						{{ isRegister ? constants.HAVE_ACCOUNT : constants.NO_ACCOUNT }}
						{{ isRegister ? constants.LOGIN_TITLE : constants.REGISTER_TITLE }}
					</button>
				</div>
			</div>
		</div>
	</div>
</template>

<script lang="ts">
	import { ref, watch } from "vue";
	import { handleLogin, handleRegister } from "@/services/authService";
	import { useRouter } from "vue-router";
	import { ROUTES } from "@/constants/routes";
	import { LOGIN_CONSTANTS as strings } from "@/constants/strings";

	export default {
		name: "Login",
		setup() {
			const username = ref<string>("");
			const password = ref<string>("");
			const isRegister = ref<boolean>(false);
			const usernameError = ref<string>("");
			const passwordError = ref<string>("");
			const isLoading = ref<boolean>(false);
			const successMessage = ref<string>("");
			const errorMessage = ref<string>("");
			const router = useRouter();

			const validateUsername = (): boolean => {
				usernameError.value = "";
				if (username.value.length < 5) {
					usernameError.value = strings.USERNAME_MIN_LENGTH;
					return false;
				}
				return true;
			};

			const validatePassword = (): boolean => {
				passwordError.value = "";
				if (password.value.length < 8) {
					passwordError.value = strings.PASSWORD_MIN_LENGTH;
					return false;
				}
				return true;
			};

			const validateForm = (): boolean => {
				const isUsernameValid = validateUsername();
				const isPasswordValid = validatePassword();
				return isUsernameValid && isPasswordValid;
			};

			const handleSubmit = async (): Promise<void> => {
				if (!validateForm()) return;
				isLoading.value = true;
				errorMessage.value = "";
				successMessage.value = "";

				try {
					if (isRegister.value) {
						await handleRegister(username.value, password.value);

						try {
							// After successful registration, attempt login
							await handleLogin(username.value, password.value);
							successMessage.value = strings.REGISTER_SUCCESS;
							setTimeout(() => {
								router.push(ROUTES.CHAT);
							}, 1000);
						} catch (loginError: any) {
							// If login fails after registration
							errorMessage.value = loginError.message;
						}
					} else {
						// Handle login flow
						await handleLogin(username.value, password.value);
						successMessage.value = strings.LOGIN_SUCCESS;
						setTimeout(() => {
							router.push(ROUTES.CHAT);
						}, 1000);
					}
				} catch (error: any) {
					errorMessage.value = error.message;
				} finally {
					isLoading.value = false;
					setTimeout(() => {
						if (errorMessage.value) errorMessage.value = "";
						if (successMessage.value) successMessage.value = "";
					}, 5000);
				}
			};

			const toggleRegister = (): void => {
				isRegister.value = !isRegister.value;

				usernameError.value = "";
				passwordError.value = "";
			};

			watch(username, () => {
				if (usernameError.value) usernameError.value = "";
			});

			watch(password, () => {
				if (passwordError.value) passwordError.value = "";
			});

			return {
				username,
				password,
				isRegister,
				usernameError,
				passwordError,
				handleSubmit,
				validateUsername,
				validatePassword,
				toggleRegister,
				constants: strings,
				isLoading,
				successMessage,
				errorMessage,
				handleLogin,
				handleRegister,
			};
		},
	};
</script>

<style scoped></style>
