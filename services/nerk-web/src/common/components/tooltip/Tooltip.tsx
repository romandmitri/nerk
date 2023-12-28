import { getTooltipColorInfo, TooltipColor, TooltipColorInfo } from "@/src/common/components/tooltip/TooltipColor";
import { getTooltipPositionStyle } from "@/src/common/components/tooltip/TooltipPosition";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { consoleLog } from "@/src/common/utility/log/Log";
import { CSSProperties, ReactElement, ReactNode, useEffect, useReducer, useRef } from "react";
import { createPortal } from "react-dom";
import styled, { CSSProp, keyframes } from "styled-components";

const Root = styled.div<{
	$cssRoot?: CSSProp;
}>`
	& {
		align-items: stretch;
		//background: cyan; // debug.
		cursor: pointer;
		display: flex;
		flex-direction: column;
		${(p) => p.$cssRoot};
	}
`;

const RootOutlet = styled.div`
	& {
		pointer-events: none;
		position: fixed;
		bottom: 0;
		left: 0;
		right: 0;
		top: 0;
		z-index: 2;
	}
`;

const RootSizer = styled.div`
	& {
		box-sizing: border-box;
		padding: ${StyleCommon.ModalPadding / 4}px;
		pointer-events: none;
		position: absolute;
		visibility: hidden;
	}
`;

const RootPosition = styled.div`
	&& {
		box-sizing: border-box;
		padding: ${StyleCommon.ModalPadding / 4}px;
		position: absolute;
	}
`;

const RootContentAnimation = keyframes`
	from {
		opacity: 0;
	}
	to {
		opacity: 1;
	}
`;

const RootContent = styled.div<{
	$info: TooltipColorInfo;
}>`
	&& {
		${StyleCommon.BoxShadow};
		animation: ${RootContentAnimation} 200ms linear both;
		border-radius: 4px;
		box-sizing: border-box;
		font-size: 0.8em;
		font-weight: normal;
		max-width: 320px;
		//padding: 2px 4px;
		padding: 4px;
		// padding: ${StyleCommon.ModalPadding / 4}px ${StyleCommon.ModalPadding / 2}px;
		white-space: pre-wrap;

		${(p) => p.$info.Css};
	}

	&& b {
		font-weight: bold;
	}
`;

interface TooltipState {
	mode: TooltipMode;
	style: CSSProperties;
}

enum TooltipMode {
	Hidden = "hidden",
	Sizing = "sizing",
	Showing = "showing",
}

type StateReducer = (state: TooltipState, action: StateActionInterface) => TooltipState;

enum StateAction {
	Hide = "hide",
	ShowSizer = "show-sizer",
	MeasureSizer = "measure-sizer",
	Show = "show",
}

type StateActionInterface =
	| { type: StateAction.Hide }
	| { type: StateAction.ShowSizer }
	| { type: StateAction.MeasureSizer; target: HTMLDivElement; sizer: HTMLDivElement }
	| { type: StateAction.Show };

const stateReducer = (state: TooltipState, action: StateActionInterface): TooltipState => {
	consoleLog("Tooltip.stateReducer", action.type, { state: state, action: action });
	switch (action.type) {
		case StateAction.Hide: {
			return {
				mode: TooltipMode.Hidden,
				style: {},
			};
		}
		case StateAction.ShowSizer: {
			return {
				mode: TooltipMode.Sizing,
				style: {},
			};
		}
		case StateAction.MeasureSizer: {
			return {
				mode: TooltipMode.Sizing,
				style: getTooltipPositionStyle(action.target, action.sizer),
			};
		}
		case StateAction.Show: {
			return {
				...state,
				mode: TooltipMode.Showing,
			};
		}
	}
};

interface Props {
	children: ReactElement;
	cssTarget?: CSSProp;
	tooltip?: () => ReactNode;
	tooltipColor?: TooltipColor;
}

export const Tooltip = (p: Props) => {
	// const lc = useContext(LayoutContext); // resize

	const isTooltip = Boolean(p.tooltip);
	const refIsShowing = useRef<boolean>(false);

	const [state, stateDispatch] = useReducer<StateReducer>(stateReducer, {
		mode: TooltipMode.Hidden,
		style: {},
	} as TooltipState);

	const refTarget = useRef<HTMLDivElement>(null);
	const refSizer = useRef<HTMLDivElement>(null);

	const color = p.tooltipColor ?? TooltipColor.Default;
	const colorInfo = getTooltipColorInfo(color);

	const handleEnter = () => {
		refIsShowing.current = true;
		stateDispatch({ type: StateAction.ShowSizer });
	};

	useEffect(() => {
		const isEnter = refIsShowing.current;
		if (state.mode == TooltipMode.Sizing && isEnter) {
			stateDispatch({ type: StateAction.MeasureSizer, target: refTarget.current!, sizer: refSizer.current! });
			stateDispatch({ type: StateAction.Show });
		}
	}, [state.mode]);

	const handleLeave = () => {
		refIsShowing.current = false;
		stateDispatch({ type: StateAction.Hide });
	};

	if (!isTooltip) {
		return p.children;
	}

	const content = p.tooltip!();

	return (
		<>
			<Root
				//
				$cssRoot={p.cssTarget}
				className={"Tooltip"}
				onMouseEnter={isTooltip ? handleEnter : undefined}
				onMouseLeave={isTooltip ? handleLeave : undefined}
				ref={refTarget}
			>
				{p.children}
			</Root>
			{state.mode == TooltipMode.Sizing &&
				createPortal(
					<RootOutlet>
						<RootSizer ref={refSizer}>
							<RootContent $info={colorInfo}>{content}</RootContent>
						</RootSizer>
					</RootOutlet>,
					document.body
				)}
			{state.mode == TooltipMode.Showing &&
				createPortal(
					<RootOutlet>
						<RootPosition style={state.style}>
							<RootContent $info={colorInfo}>{content}</RootContent>
						</RootPosition>
					</RootOutlet>,
					document.body
				)}
		</>
	);
};
