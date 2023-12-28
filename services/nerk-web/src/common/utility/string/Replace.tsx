import { ReactNode } from "react";
import reactStringReplace from "react-string-replace";

type ReplaceKeys = {
	[key: string]: ReactNode;
};

export const stringReplace = (input: ReactNode, keys: ReplaceKeys) => {
	let output: ReactNode = input;
	Object.entries(keys).forEach(([k, v]) => {
		output = reactStringReplace(output as string, `{${k}}`, () => v);
	});
	return <>{output}</>;
};
