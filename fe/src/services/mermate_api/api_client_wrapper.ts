import axios from "axios";
import { Configuration, AuthApi, ChatsApi, MessagesApi, UserApi } from "./mermate-api-gen-client-ts";
import type {
	DtosUserLoginRequest,
	DtosTokenResponse,
	DtosTokenRefreshRequest,
	DtosUserRegisterRequest,
	DtosChatListResponse,
	DtosChatCreateRequest,
	DtosChatResponse,
	DtosMessageListResponse,
	DtosMessageSendRequest,
	DtosMessageResponse,
	DtosUserResponse,
	DtosSettingsResponse,
	DtosSettingsUpdateRequest,
} from "./mermate-api-gen-client-ts";
import { useMainStore } from "@/stores/main";

const axiosInstance = axios.create({
	baseURL: "http://localhost",
});

const configuration = new Configuration({
	baseOptions: { timeout: 2 * 60000 },
	apiKey: () => {
		const mainStore = useMainStore();
		return "Bearer " + mainStore.tokens?.access_token || "";
	},
});

let isRefreshing = false;
let failedQueue: any[] = [];

const processQueue = (error: any, token: string | null = null) => {
	failedQueue.forEach(prom => {
		if (error) {
			prom.reject(error);
		} else {
			prom.resolve(token);
		}
	});
	failedQueue = [];
};

axiosInstance.interceptors.response.use(
	response => response,
	async error => {
		const originalRequest = error.config;
		const mainStore = useMainStore();

		if (
			error.response &&
			error.response.status === 401 &&
			error.response.data &&
			error.response.data.detail === "Token expired" &&
			mainStore.tokens?.refresh_token &&
			!originalRequest._retry
		) {
			// Mark the request as retried to prevent infinite loops
			originalRequest._retry = true;

			// If refreshing is in progress, return a promise that will retry the request when the token is refreshed
			if (isRefreshing) {
				return new Promise((resolve, reject) => {
					failedQueue.push({ resolve, reject });
				})
					.then(token => {
						originalRequest.headers["Authorization"] = "Bearer " + token;
						return axiosInstance(originalRequest);
					})
					.catch(err => {
						return Promise.reject(err);
					});
			}

			// If refreshing is not in progress, set the flag to true
			isRefreshing = true;

			return new Promise(async (resolve, reject) => {
				try {
					// Try to refresh the token
					const tokenResponse = await refreshTokens({
						refresh_token: mainStore.tokens?.refresh_token || "",
					});

					mainStore.setTokens({
						access_token: tokenResponse.access_token || "",
						refresh_token: tokenResponse.refresh_token || "",
						expires_at: tokenResponse.expires_at || "",
					});

					originalRequest.headers["Authorization"] = "Bearer " + tokenResponse.access_token;

					processQueue(null, tokenResponse.access_token);
					resolve(axiosInstance(originalRequest));
				} catch (refreshError) {
					processQueue(refreshError, null);
					mainStore.logout();
					window.location.reload();
					reject(refreshError);
				} finally {
					isRefreshing = false;
				}
			});
		}

		return Promise.reject(error);
	}
);

const authApi = new AuthApi(configuration, undefined, axiosInstance);
const chatsApi = new ChatsApi(configuration, undefined, axiosInstance);
const messagesApi = new MessagesApi(configuration, undefined, axiosInstance);
const userApi = new UserApi(configuration, undefined, axiosInstance);

// Auth endpoints
export const login = async (userData: DtosUserLoginRequest): Promise<DtosTokenResponse> => {
	const response = await authApi.authLoginPost(userData);
	return response.data;
};

export const logout = async (): Promise<void> => {
	await authApi.authLogoutPost();
};

export const refreshTokens = async (tokenData: DtosTokenRefreshRequest): Promise<DtosTokenResponse> => {
	const response = await authApi.authRefreshPost(tokenData);
	return response.data;
};

export const register = async (userData: DtosUserRegisterRequest): Promise<void> => {
	await authApi.authRegisterPost(userData);
};

// Chats endpoints
export const fetchChats = async (): Promise<DtosChatListResponse> => {
	const response = await chatsApi.apiV1ChatsGet();
	return response.data;
};

export const createChat = async (chatData: DtosChatCreateRequest): Promise<DtosChatResponse> => {
	const response = await chatsApi.apiV1ChatsPost(chatData);
	return response.data;
};

export const deleteChat = async (chatId: string): Promise<void> => {
	await chatsApi.apiV1ChatsIdDelete(chatId);
};

// Messages endpoints
export const fetchMessages = async (chatId: string): Promise<DtosMessageListResponse> => {
	const response = await messagesApi.apiV1ChatsChatIdMessagesGet(chatId);
	return response.data;
};

export const sendMessage = async (chatId: string, messageData: DtosMessageSendRequest): Promise<DtosMessageResponse> => {
	const response = await messagesApi.apiV1ChatsChatIdMessagesPost(chatId, messageData);
	return response.data;
};

export const fetchUserProfile = async (): Promise<DtosUserResponse> => {
	const response = await userApi.apiV1UserGet();
	return response.data;
};

export const fetchUserSettings = async (): Promise<DtosSettingsResponse> => {
	const response = await userApi.apiV1UserSettingsGet();
	return response.data;
};

export const updateUserSettings = async (settingsData: DtosSettingsUpdateRequest): Promise<DtosSettingsResponse> => {
	const response = await userApi.apiV1UserSettingsPut(settingsData);
	return response.data;
};
