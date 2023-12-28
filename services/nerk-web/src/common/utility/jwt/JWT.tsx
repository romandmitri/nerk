/**
 * Unwraps JWT token string.
 * Does NOT validate!
 */
export const Parse = (t?: string): any => {
	if (!t) {
		return null;
	}
	try {
		return JSON.parse(atob(t!.split(".")[1]));
	} catch (err) {
		// TODO: reidenzon - Log via API.
		return null;
	}
};
