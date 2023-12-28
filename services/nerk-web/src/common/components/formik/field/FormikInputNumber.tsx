import { FieldStyle } from "@/src/common/components/field/FieldStyle";
import { FormikField } from "@/src/common/components/formik/FormikField";
import { useField, useFormikContext } from "formik";
import { KeyboardEvent, ReactNode, useRef } from "react";
import styled from "styled-components";

const RootContent = styled.div`
	& {
		display: flex;
		flex: 1;
		flex-direction: row;
		align-items: center;
	}
`;

const RootInput = styled.input`
	& {
		${FieldStyle.Rest};
		flex: 1;
		min-width: 0;
	}

	&:focus,
	&:hover {
		${FieldStyle.Active};
	}
`;

interface Props {
	description?: ReactNode;
	label?: ReactNode;
	isDisabled?: boolean;
	isFocus?: boolean;
	name: string;
	placeholder?: string;
	step?: number;
	type?: string;
}

export const FormikInputNumber = (p: Props) => {
	const formik = useFormikContext();
	const [field, meta, helpers] = useField<number>(p.name);

	const refInput = useRef<HTMLInputElement>(null);

	const handleKeyDown = async (e: KeyboardEvent) => {
		// consoleLog("FormikInputNumber.handleKeyDown", e);
		if (e.key == "Enter" || e.keyCode == 13) {
			formik.handleSubmit();
		}
	};

	return (
		<FormikField label={p.label} description={p.description} name={p.name}>
			<RootContent>
				<RootInput
					//
					autoComplete={"off"}
					autoFocus={p.isFocus}
					disabled={p.isDisabled}
					name={p.name}
					onBlur={formik.handleBlur}
					onChange={formik.handleChange}
					onKeyDown={handleKeyDown}
					placeholder={p.placeholder}
					step={p.step ?? "any"}
					type={"number"}
					defaultValue={meta.value}
					// value={meta.value}
					ref={refInput}
				/>
			</RootContent>
		</FormikField>
	);
};
