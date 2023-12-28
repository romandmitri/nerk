import { FieldStyle } from "@/src/common/components/field/FieldStyle";
import { FormikField } from "@/src/common/components/formik/FormikField";
import { Symbol, SymbolIcon } from "@/src/common/components/symbol/Symbol";
import { useDocumentKey } from "@/src/modules/layout/context/useDocumentKey";
import { useFormikContext } from "formik";
import { ReactNode, useRef } from "react";
import styled from "styled-components";

const RootContent = styled.div`
	& {
		align-items: center;
		display: flex;
		flex: 1;
		flex-direction: row;
		gap: 4px;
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
	icon?: SymbolIcon;
	name: string;
	onBlur?: () => void;
	placeholder?: string;
	type?: string;
}

export const FormikInputText = (p: Props) => {
	const formik = useFormikContext();
	const meta = formik.getFieldMeta<string>(p.name);

	const refInput = useRef<HTMLInputElement>(null);

	useDocumentKey({
		onEscape: (e) => refInput.current?.blur(),
	});

	return (
		<FormikField label={p.label} description={p.description} name={p.name}>
			<RootContent>
				<RootInput
					//
					autoComplete={"off"}
					autoFocus={p.isFocus}
					disabled={p.isDisabled}
					name={p.name}
					onBlur={(e) => {
						p.onBlur?.();
						formik.handleBlur(e);
					}}
					onChange={formik.handleChange}
					placeholder={p.placeholder}
					type={p.type ?? "text"}
					defaultValue={meta.value}
					ref={refInput}
					// value={meta.value}
				/>
				<Symbol icon={p.icon} />
			</RootContent>
		</FormikField>
	);
};
