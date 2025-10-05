export interface Language {
	language_id: string;
	name: string;
}

export const languages: Language[] = [
	{ language_id: "ru", name: "Русский" },
	{ language_id: "en", name: "English" },
];

export const themeList: string[] = [
	"light",
	"dark",
	"retro",
	"valentine",
	"forest",
	"lofi",
	"nord",
	"wireframe",
	"luxury",
	"business",
];
