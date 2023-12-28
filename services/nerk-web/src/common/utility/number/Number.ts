export const getNumberHuman = (input: number): string => {
	let outputSize = 0;
	let output = "";
	["", "K", "M", "B", "T"].every((unit, index) => {
		outputSize = input / Math.pow(1000, index);
		if (outputSize < 1000) {
			output = outputSize.toFixed() + unit;
			return false;
		}
		return true;
	});
	return output;
};
