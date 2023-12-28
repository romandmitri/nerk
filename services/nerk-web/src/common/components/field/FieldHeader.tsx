import { FieldDescription } from "@/src/common/components/field/FieldDescription";
import { FieldLabel } from "@/src/common/components/field/FieldLabel";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
	}
`;

interface Props {
	label?: ReactNode;
	description?: ReactNode;
}

export const FieldHeader = (p: Props) => {
	const isHeader = Boolean(p.label) || Boolean(p.description);
	if (!isHeader) {
		return null;
	}
	return (
		<Root>
			{p.label && <FieldLabel>{p.label}</FieldLabel>}
			{p.description && <FieldDescription>{p.description}</FieldDescription>}
		</Root>
	);
};
