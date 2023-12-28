import { Panel } from "@/src/common/components/card-panel/Panel";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		display: flex;
		flex-direction: column;
		flex: 1;
	}
`;

interface Props {
	children?: ReactNode;
}

export const PanelContent = (p: Props) => {
	return (
		<Panel>
			<Root>{p.children}</Root>
		</Panel>
	);
};
