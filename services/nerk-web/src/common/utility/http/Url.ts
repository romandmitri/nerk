export const isUrlValid = (s?: string): boolean => {
	if (!s) {
		return false;
	}
	try {
		return Boolean(new URL(s!));
	} catch (err) {
		return false;
	}
};
