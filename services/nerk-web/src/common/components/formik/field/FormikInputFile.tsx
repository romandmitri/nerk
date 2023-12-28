import { FieldStyle } from "@/src/common/components/field/FieldStyle";
import { FormikField } from "@/src/common/components/formik/FormikField";
import { consoleCatch } from "@/src/common/utility/log/Log";
import { MimeType } from "@/src/common/utility/mime/MimeType";
import { useField, useFormikContext } from "formik";
import { ChangeEvent, ReactNode } from "react";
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
	mimeAccept?: MimeType[];
	name: string;
}

export const FormikInputFile = (p: Props) => {
	const formik = useFormikContext();
	const [field, meta, helpers] = useField<FileList | undefined>(p.name);
	// const meta = formik.getFieldMeta<FileList>(p.name);
	// const helpers = formik.getFieldHelpers<FileList>(p.name);
	return (
		<FormikField label={p.label} description={p.description} name={p.name}>
			<RootContent>
				<RootInput
					//
					accept={p.mimeAccept?.join(",")}
					autoFocus={p.isFocus}
					disabled={p.isDisabled}
					name={p.name}
					onBlur={formik.handleBlur}
					onChange={(e: ChangeEvent<HTMLInputElement>) => {
						helpers.setValue(e.target.files ?? undefined).catch(consoleCatch);
					}}
					type={"file"}
					// defaultValue={meta.value}
				/>
			</RootContent>
		</FormikField>
	);
};
