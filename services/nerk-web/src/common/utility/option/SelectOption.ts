import { ReactNode } from "react";

export type SelectOptionValue = string | any;

export interface SelectOption<Value extends SelectOptionValue> {
	/** @deprecated TODO: reidenzon - Use [content] instead! */
	caption?: string;
	content?: ReactNode;
	value: Value;
	isSelected?: boolean;
}
