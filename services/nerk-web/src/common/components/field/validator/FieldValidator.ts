import { Dispatch, ReactNode, SetStateAction, useState } from "react";

export interface FieldValidator<Value> {
	(value: Value): FieldValidatorResponse | undefined;
}

export interface FieldValidatorResponse {
	isValid: boolean;
	errList: ReactNode[];
}

export const getValidatorResponse = <Value>(value: Value, validators?: FieldValidator<Value>[]): FieldValidatorResponse => {
	let isValid = true;
	const errList: ReactNode[] = [];

	validators?.forEach((validator) => {
		const result = validator(value);
		if (!(result?.isValid ?? true)) {
			isValid = false;
		}
		errList.push(...(result?.errList ?? []));
	});

	return {
		isValid: isValid,
		errList: errList,
	};
};

export const useFieldValidatorResponse = (): [FieldValidatorResponse, Dispatch<SetStateAction<FieldValidatorResponse>>] => {
	const [response, setResponse] = useState<FieldValidatorResponse>({
		isValid: true,
		errList: [],
	});
	return [response, setResponse];
};
