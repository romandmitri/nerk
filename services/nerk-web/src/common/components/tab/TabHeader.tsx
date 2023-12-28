import { TabHeaderItem } from "@/src/common/components/tab/TabHeaderItem";
import { TabSeparatorLeft } from "@/src/common/components/tab/TabSeparatorLeft";
import { TabSeparatorRight } from "@/src/common/components/tab/TabSeparatorRight";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		//align-items: end;
		align-items: stretch;
		display: flex;
		flex-direction: row;
		//min-height: 48px;
		//padding-top: ${StyleCommon.ModalPadding}px;
		//margin-bottom: -1px;
	}
`;

interface Props {
	contentLeft?: ReactNode;
	toolbar?: ReactNode;
	children: ReactNode[];
}

export const TabHeader = (p: Props) => {
	const cLength = p.children.length;
	return (
		<Root>
			{<TabSeparatorLeft>{p.contentLeft}</TabSeparatorLeft>}
			{p.children.map((c, cIndex) => {
				const isFirst = cIndex == 0;
				return (
					<TabHeaderItem
						//
						key={cIndex}
						isFirst={isFirst}
						child={c}
					/>
				);
			})}
			{<TabSeparatorRight toolbar={p.toolbar} />}
		</Root>
	);
};
