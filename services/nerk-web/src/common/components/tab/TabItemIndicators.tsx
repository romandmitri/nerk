import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		display: flex;
		font-size: 0.8em;
	}
`;

interface Props {
	children?: ReactNode;
}

export const TabItemIndicators = (p: Props) => {
	return <>{p.children && <Root>{p.children}</Root>}</>;
};
