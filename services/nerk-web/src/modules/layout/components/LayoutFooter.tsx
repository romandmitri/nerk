import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		border-top: 1px solid ${StyleColor.Border};
		display: flex;
		justify-content: center;
	}
`;

const RootWidth = styled.div`
	& {
		${StyleCommon.LayoutWidth};
		align-items: center;
		//border: 1px solid gray;
		//border-top: none;
		display: flex;
		flex-direction: row;
		//justify-content: right;
		gap: 4px;
		//padding: 4px;
	}
`;

interface Props {
	contentLeft?: ReactNode;
	contentRight?: ReactNode;
}

export const LayoutFooter = (p: Props) => {
	return (
		<Root>
			<RootWidth>
				{p.contentLeft}
				{p.contentRight}
			</RootWidth>
		</Root>
	);
};
