import { FieldHeader } from "@/src/common/components/field/FieldHeader";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
`;

const RootRow = styled.div`
	& {
		align-items: start;
		display: flex;
		flex: 1;
		flex-direction: row;
		gap: 12px;
	}
`;

interface Props {
	label?: ReactNode;
	description?: ReactNode;
	children?: ReactNode;
}

export const FieldRow = (p: Props) => {
	return (
		<Root className={"FieldRow"}>
			<FieldHeader label={p.label} description={p.description} />
			<RootRow>{p.children}</RootRow>
		</Root>
	);
};
