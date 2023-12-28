// https://stackoverflow.com/questions/8279859/get-first-letter-of-each-word-in-a-string-in-javascript
export const getStringAcronym = (s?: string): string => {
	const str = s ?? "";
	const acronym = str.split(/\s/).reduce((r, word) => (r += word.slice(0, 1)), "");
	return acronym.toUpperCase();
};
