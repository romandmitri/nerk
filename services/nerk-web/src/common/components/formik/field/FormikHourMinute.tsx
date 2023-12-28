import { FieldStyle } from "@/src/common/components/field/FieldStyle";
import { FormikField } from "@/src/common/components/formik/FormikField";
import { useFormikContext } from "formik";
import { ReactNode } from "react";
import styled from "styled-components";

const RootContent = styled.div`
	& {
		align-items: center;
		display: flex;
		flex: 1;
		flex-direction: row;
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
}

export const FormikHourMinute = (p: Props) => {
	const formik = useFormikContext();
	const meta = formik.getFieldMeta<string>(p.name);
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
					placeholder={p.placeholder}
					step={"00:00"}
					type={"time"}
					defaultValue={meta.value}
					// value={meta.value}
				/>
			</RootContent>
		</FormikField>
	);
};
