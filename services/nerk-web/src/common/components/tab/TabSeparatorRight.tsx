import { StyleCommon } from "@/src/common/style/StyleCommon";
import { LayoutToolbar } from "@/src/modules/layout/components/LayoutToolbar";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex: 1;
		flex-direction: row;
		justify-content: end;
		padding: ${StyleCommon.ModalPadding / 4}px 0;
		z-index: 2;
	}
`;

interface Props {
	toolbar?: ReactNode;
}

export const TabSeparatorRight = (p: Props) => {
	return (
		<Root>
			<LayoutToolbar isGap>{p.toolbar}</LayoutToolbar>
		</Root>
	);
};
