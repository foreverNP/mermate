import { login as apiLogin, register as apiRegister, logout as apiLogout } from "@/services/mermate_api/api_client_wrapper";
import { useMainStore } from "@/stores/main";
import { formatErrorMessage } from "@/services/utils";
import { ERROR_LOGIN_FAILED, ERROR_REGISTRATION_FAILED } from "@/constants/errorMessages";
import type { TokenData } from "@/models/models";

export async function handleLogin(username: string, password: string): Promise<void> {
	const mainStore = useMainStore();

	try {
		const tokenData = await apiLogin({
			email: username,
			password,
		});

		const tokens: TokenData = {
			access_token: tokenData.access_token || "",
			refresh_token: tokenData.refresh_token || "",
			expires_at: tokenData.expires_at || "",
		};

		mainStore.setTokens(tokens);
	} catch (err) {
		throw new Error(formatErrorMessage(err, ERROR_LOGIN_FAILED));
	}
}

export async function handleRegister(username: string, password: string): Promise<void> {
	try {
		await apiRegister({
			email: username,
			password,
		});
	} catch (err) {
		throw new Error(formatErrorMessage(err, ERROR_REGISTRATION_FAILED));
	}
}

export async function logout(): Promise<void> {
	const mainStore = useMainStore();

	try {
		await apiLogout();
	} catch (err) {
		console.error("Logout API call failed:", err);
	}

	mainStore.logout();
	window.location.reload();
}
