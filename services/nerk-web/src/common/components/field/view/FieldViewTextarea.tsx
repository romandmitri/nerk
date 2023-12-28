import { ReactNode } from "react";
import { Field } from "@/src/common/components/field/Field";
import styled from "styled-components";

const RootContent = styled.div`
	& {
		flex: 1;
		margin: 0;
		white-space: pre-wrap;
	}
`;

interface Props {
	label?: ReactNode;
	value?: ReactNode;
}

export const FieldViewTextarea = (p: Props) => {
	return (
		<Field label={p.label}>
			<RootContent>{p.value}</RootContent>
		</Field>
	);
};
