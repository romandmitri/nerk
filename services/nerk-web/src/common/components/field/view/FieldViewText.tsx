import { ReactNode } from "react";
import { Field } from "@/src/common/components/field/Field";

interface Props {
	label?: ReactNode;
	value?: ReactNode;
}

export const FieldViewText = (p: Props) => {
	return <Field label={p.label}>{p.value}</Field>;
};
