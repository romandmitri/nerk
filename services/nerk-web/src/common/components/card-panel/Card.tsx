import { StyleColor } from "@/src/common/style/StyleColor";
import { LayoutToolbarWithHover } from "@/src/modules/layout/components/LayoutToolbar";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		border: 1px solid transparent;
		border-radius: 4px;
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 2px;
		transition-duration: 200ms;
		transition-property: background, border;
	}

	&.flex {
		flex: 1;
	}

	&.clickable {
		cursor: pointer;
	}

	&:hover {
		background: ${StyleColor.CardActive};
		border-color: ${StyleColor.CardBorder};
	}

	&.selected {
		background: ${StyleColor.CardActive};
		border-color: ${StyleColor.CardBorder};
	}
`;

const RootHeader = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		gap: 4px;
	}
`;

const RootTitle = styled.div`
	& {
		align-items: center;
		display: flex;
		flex: 1;
		flex-direction: row;
		gap: 4px;
	}
`;

const RootContent = styled.div`
	& {
		align-items: center;
		display: flex;
		flex: 1;
		flex-direction: row;
		gap: 4px;
	}
`;

const RootToolbar = LayoutToolbarWithHover(Root);

interface Props {
	isFlex?: boolean;
	isSelected?: boolean;
	onClick?: () => void;
	onDoubleClick?: () => void;
	onMouseEnter?: () => void;
	onMouseLeave?: () => void;
	header?: ReactNode;
	toolbar?: ReactNode;
	children?: ReactNode;
}

export const Card = (p: Props) => {
	return (
		<Root
			//
			className={`Card ${p.isFlex && "flex"} ${p.onClick && "clickable"} ${p.isSelected && "selected"}`}
			onClick={p.onClick}
			onDoubleClick={p.onDoubleClick}
			onMouseEnter={p.onMouseEnter}
			onMouseLeave={p.onMouseLeave}
		>
			<RootHeader>
				<RootTitle>{p.header}</RootTitle>
				<RootToolbar>{p.toolbar}</RootToolbar>
			</RootHeader>
			{p.children && <RootContent>{p.children}</RootContent>}
		</Root>
	);
};
