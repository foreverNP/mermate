export const formatErrorMessage = (
	err: any,
	defaultMessage: string
): string => {
	console.log(`Error while ${defaultMessage}:`, err);

	if (err && err.response) {
		const { code, title, detail } = err.response.data || {};

		if (detail) {
			return `${defaultMessage}: ${detail}`;
		} else if (title) {
			return `${defaultMessage}: ${title}`;
		}
	}

	return defaultMessage;
};
