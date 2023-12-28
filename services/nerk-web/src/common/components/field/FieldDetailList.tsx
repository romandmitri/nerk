import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		display: grid;
		//grid-row-gap: 4px;
		grid-column-gap: 12px;
		grid-template-columns: auto auto;
	}
`;

interface Props {
	children?: ReactNode;
}

export const FieldDetailList = (p: Props) => {
	return <Root>{p.children}</Root>;
};
