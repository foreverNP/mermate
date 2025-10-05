import {
	fetchUserProfile as apiFetchUserProfile,
	fetchUserSettings as apiFetchUserSettings,
	updateUserSettings as apiUpdateUserSettings,
} from "@/services/mermate_api/api_client_wrapper";
import { formatErrorMessage } from "@/services/utils";
import { ERROR_FETCH_USER_PROFILE, ERROR_FETCH_USER_SETTINGS, ERROR_UPDATE_USER_SETTINGS } from "@/constants/errorMessages";
import type { User, UserSettings } from "@/models/models";
import { useMainStore } from "@/stores/main";

export async function fetchUserProfile(): Promise<User> {
	try {
		const response = await apiFetchUserProfile();
		const userData = {
			id: response.id || "",
			email: response.email || "",
			created_at: response.created_at || "",
		};

		const mainStore = useMainStore();
		mainStore.login(userData);

		return userData;
	} catch (err) {
		throw new Error(formatErrorMessage(err, ERROR_FETCH_USER_PROFILE));
	}
}

export async function fetchUserSettings(): Promise<UserSettings> {
	try {
		const response = await apiFetchUserSettings();
		const userSettings = {
			theme: response.theme || "light",
			language_id: response.language || "ru",
		};

		const mainStore = useMainStore();
		mainStore.updateSettings(userSettings);

		return userSettings;
	} catch (err) {
		throw new Error(formatErrorMessage(err, ERROR_FETCH_USER_SETTINGS));
	}
}

export async function updateUserSettings(settingsData: UserSettings): Promise<UserSettings> {
	try {
		const response = await apiUpdateUserSettings({
			theme: settingsData.theme,
			language: settingsData.language_id,
		});
		return {
			theme: response.theme || "light",
			language_id: response.language || "ru",
			updated_at: response.updated_at || "",
		};
	} catch (err) {
		throw new Error(formatErrorMessage(err, ERROR_UPDATE_USER_SETTINGS));
	}
}
