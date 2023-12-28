import { TabItemIndicators } from "@/src/common/components/tab/TabItemIndicators";
import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import React, { MouseEvent, ReactNode } from "react";
import { useNavigate } from "react-router";
import styled from "styled-components";

const paddingVertical = StyleCommon.ModalPadding / 2;

const Root = styled.a`
	& {
		align-items: center;
		background: ${StyleColor.TabBackground};
		//border: 1px solid ${StyleColor.Border};
		//border-top-left-radius: 4px;
		//border-top-right-radius: 4px;
		box-sizing: border-box;
		display: flex;
		flex-direction: row;
		font-weight: normal;
		font-size: 0.8em;
		text-decoration: none;
		transition-duration: 200ms;
		transition-property: background, border, color, font-size, margin, padding;

		gap: 2px;
		padding: ${paddingVertical}px ${paddingVertical}px;
	}

	&:hover {
		text-decoration: none;
	}

	&.inactive {
		background: ${StyleColor.TabBackgroundRest};
		cursor: pointer;
		font-size: 0.8em;
		padding-bottom: ${paddingVertical - 1}px;
		margin-bottom: 1px;
		z-index: 0;
	}

	&.inactive:hover {
		background: ${StyleColor.CardActive};
	}

	&.active {
		//color: ${StyleColor.CardBorder};
		z-index: 2;
	}
`;

interface Props {
	children: ReactNode;
	isActive?: boolean;
	onClick?: () => void;
	pathTo?: string;
	indicators?: ReactNode;
}

export const TabItem = (p: Props) => {
	const navigate = useNavigate();
	const pathTo = p.pathTo;

	const handleClick = (e: MouseEvent<HTMLAnchorElement>) => {
		const isNewTab = e.ctrlKey;
		if (pathTo) {
			if (!isNewTab) {
				e.preventDefault();
				navigate(pathTo);
			}
		}
		p.onClick?.();
	};

	return (
		<Root
			//
			className={`${p.isActive ? "active" : "inactive"}`}
			href={p.pathTo}
			onClick={handleClick}
		>
			{p.children}
			<TabItemIndicators>{p.indicators}</TabItemIndicators>
		</Root>
	);
};
