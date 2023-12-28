import { CardListHeader } from "@/src/common/components/card-panel/CardListHeader";
import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { LayoutScroll } from "@/src/modules/layout/components/LayoutScroll";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		background: ${StyleColor.BackgroundPaper};
		//border: 1px solid ${StyleColor.Border};
		//border-radius: 4px;
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: ${StyleCommon.ModalPadding / 2}px;
		//max-width: 320px;
		padding: ${StyleCommon.ModalPadding}px;
	}

	&.standby {
		opacity: 0.5;
	}

	&:last-of-type {
		border-top-right-radius: ${StyleCommon.ModalPadding}px;
	}
`;

const RootList = styled.div`
	& {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: ${StyleCommon.ModalPadding / 2}px;
	}
`;

interface Props {
	isStandby?: boolean;
	title?: ReactNode;
	toolbar?: ReactNode;
	children?: ReactNode;
}

export const CardList = (p: Props) => {
	const isStandby = Boolean(p.isStandby);
	return (
		<Root className={`CardList ${isStandby && "standby"}`}>
			<CardListHeader title={p.title} toolbar={p.toolbar} />
			<LayoutScroll>
				<RootList>{p.children}</RootList>
			</LayoutScroll>
		</Root>
	);
};
