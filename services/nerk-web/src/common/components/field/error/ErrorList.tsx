import { FieldError } from "@/src/common/components/field/error/FieldError";
import { FieldValidatorResponse } from "@/src/common/components/field/validator/FieldValidator";
import { StyleColor } from "@/src/common/style/StyleColor";
import { generateGuid } from "@/src/common/utility/guid/GUID";
import styled from "styled-components";

const RootErrorList = styled.div`
	& {
		margin-top: 4px;
	}
`;

const RootError = styled.div`
	& {
		border-color: ${StyleColor.Error};
		color: ${StyleColor.Error};
	}
`;

interface Props {
	validation?: FieldValidatorResponse;
}

export const ErrorList = (p: Props) => {
	const isValid = !p.validation || p.validation.isValid;
	const errList = p.validation?.errList || [];

	if (isValid) {
		return null;
	}

	return (
		<RootErrorList>
			{errList.map((err) => {
				return <FieldError key={generateGuid()} error={err} />;
			})}
		</RootErrorList>
	);
};
