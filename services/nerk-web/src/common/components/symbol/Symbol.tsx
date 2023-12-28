import { ButtonIconRoot } from "@/src/common/components/button/ButtonIcon";
import { Tooltip } from "@/src/common/components/tooltip/Tooltip";
import { TooltipColor } from "@/src/common/components/tooltip/TooltipColor";
import { StyleColor } from "@/src/common/style/StyleColor";
import { ReactNode } from "react";
import styled, { keyframes } from "styled-components";

const RootAnimationRotate = keyframes`
	from {
		transform: rotate(0deg)
	}
	to {
		transform: rotate(360deg)
	}
`;

type Color = StyleColor | string;

const Root = styled.div<{
	$color?: Color;
}>`
	& {
		color: ${(p) => p.$color ?? "inherit"};
		display: block;
		//font-size: 18px;
		font-size: 1.4em;
		//font-variation-settings: "FILL" 0, "wght" 100, "GRAD" 0, "opsz" 48; // limit
		font-variation-settings: "FILL" 0, "wght" 300, "GRAD" 0, "opsz" 48;
		//font-variation-settings: "FILL" 0, "wght" 400, "GRAD" 0, "opsz" 24;
		//font-variation-settings: "FILL" 1, "wght" 700, "GRAD" 0, "opsz" 48; // limit
		line-height: 1;
	}

	${ButtonIconRoot}.loading & {
		animation: ${RootAnimationRotate} 1s infinite linear;
	}
`;

const RootIcon = styled.div`
	${ButtonIconRoot}.loading & {
		display: none;
	}
`;

const RootLoading = styled.div`
	& {
		display: none;
	}

	${ButtonIconRoot}.loading & {
		display: initial;
	}
`;

interface Props {
	color?: Color;
	icon?: SymbolIcon | string;
	isRotate?: boolean;
	tooltip?: () => ReactNode;
	tooltipColor?: TooltipColor;
}

export const Symbol = (p: Props) => {
	if (!p.icon) {
		return null;
	}
	return (
		<Tooltip
			//
			tooltip={p.tooltip}
			tooltipColor={p.tooltipColor}
		>
			<Root className={`material-symbols-outlined `} $color={p.color}>
				<RootIcon>{p.icon}</RootIcon>
				<RootLoading>{"progress_activity"}</RootLoading>
				{/*<RootLoading>{"rotate_right"}</RootLoading>*/}
			</Root>
		</Tooltip>
	);
};

export type SymbolIcon =
	| string
	// Common icons to help autocomplete.
	// https://fonts.google.com/icons
	| "activity_zone"
	| "add"
	| "arrow_downward"
	| "arrow_upward"
	| "close"
	| "check_box"
	| "check_box_outline_blank"
	| "copy_all"
	| "delete"
	| "done"
	| "edit"
	| "home"
	| "rule"
	| "rule_settings"
	| "save"
	| "step_into"
	| "step_out"
	| "text_select_move_back_character" // rename
	| "view_week"
	| "undo";
