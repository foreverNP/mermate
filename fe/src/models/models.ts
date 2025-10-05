export interface User {
	id: string;
	email: string;
	created_at?: string;
}

export interface Chat {
	id: string;
	title: string;
	preview: string;
	messages: Message[];
	created_at?: string;
	updated_at?: string;
}

export interface Message {
	id?: string;
	sender: string;
	text: string;
	diagram?: string;
	created_at?: string;
}

export interface UserSettings {
	theme: string;
	language_id: string;
	updated_at?: string;
}

export interface TokenData {
	access_token: string;
	refresh_token: string;
	expires_at?: string;
}
