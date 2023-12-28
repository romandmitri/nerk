import { PanelTitle } from "@/src/common/components/card-panel/PanelTitle";
import { LayoutToolbar } from "@/src/modules/layout/components/LayoutToolbar";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		//align-items: start;
		//display: flex;
		//flex-direction: row;
	}
`;

const RootHeader = styled.div`
	& {
		align-items: start;
		display: flex;
		flex-direction: row;
		justify-content: space-between;
	}
`;

const RootContent = styled.div`
	& {
	}
`;

interface Props {
	toolbar?: ReactNode;
	title?: ReactNode;
	type?: ReactNode;
}

export const PanelHeader = (p: Props) => {
	return (
		<Root>
			<RootHeader>
				{/*<PanelTitle>{p.type}</PanelTitle>*/}
				<PanelTitle>{p.title}</PanelTitle>
				<LayoutToolbar>{p.toolbar}</LayoutToolbar>
			</RootHeader>
		</Root>
	);
};
