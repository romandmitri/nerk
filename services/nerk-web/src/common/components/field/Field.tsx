import { ErrorList } from "@/src/common/components/field/error/ErrorList";
import { FieldHeader } from "@/src/common/components/field/FieldHeader";
import { FieldValidatorResponse } from "@/src/common/components/field/validator/FieldValidator";
import { StyleColor } from "@/src/common/style/StyleColor";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex: 1;
		flex-direction: column;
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
	validation?: FieldValidatorResponse;
}

export const Field = (p: Props) => {
	const isValid = !p.validation || p.validation.isValid;
	return (
		<Root className={`Field ${!isValid && "invalid"}`}>
			<FieldHeader label={p.label} description={p.description} />
			<RootContent>{p.children}</RootContent>
			<ErrorList validation={p.validation} />
		</Root>
	);
};
``;
