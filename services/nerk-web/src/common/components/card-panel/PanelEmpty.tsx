import { Panel } from "@/src/common/components/card-panel/Panel";
import { GridRow } from "@/src/common/components/grid/GridRow";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex: 1;
		flex-direction: column;
		justify-content: center;
	}
`;

interface Props {}

export const PanelEmpty = (p: Props) => {
	return (
		<Panel>
			<Root>
				<GridRow>
					{/*<Symbol icon={"dangerous"} />*/}
					{/*<span>Empty</span>*/}
				</GridRow>
				{/*<div>Nothing selected.</div>*/}
			</Root>
		</Panel>
	);
};
