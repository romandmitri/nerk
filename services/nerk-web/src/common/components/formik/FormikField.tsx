import { FieldError } from "@/src/common/components/field/error/FieldError";
import { FieldHeader } from "@/src/common/components/field/FieldHeader";
import { StyleColor } from "@/src/common/style/StyleColor";
import { useFormikContext } from "formik";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: 4px;
		//min-width: 100px;
	}

	&.invalid {
		border-color: ${StyleColor.Error};
	}
`;

const RootContent = styled.div`
	& {
		display: flex;
		flex: 1;
	}
`;

interface Props {
	children: ReactNode;
	label?: ReactNode;
	description?: ReactNode;
	name: string;
}

export const FormikField = (p: Props) => {
	const formik = useFormikContext();
	const meta = formik.getFieldMeta(p.name);

	return (
		<Root className={"FormikField"}>
			<FieldHeader label={p.label} description={p.description} />
			<RootContent>{p.children}</RootContent>
			{(meta.touched || formik.submitCount >= 1) && <FieldError error={meta.error} />}
		</Root>
	);
};
