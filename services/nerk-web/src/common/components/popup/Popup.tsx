import { getPopupPositionStyle } from "@/src/common/components/popup/PopupPosition";
import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { GUID } from "@/src/common/utility/guid/GUID";
import { consoleLog } from "@/src/common/utility/log/Log";
import { LayoutContext } from "@/src/modules/layout/context/LayoutProvider";
import React, { CSSProperties, ReactNode, useContext, useEffect, useReducer, useRef, useState } from "react";
import { createPortal } from "react-dom";
import styled, { keyframes } from "styled-components";

const RootAnimation = keyframes`
	from {
		opacity: 0;
	}
	to {
		opacity: 1;
	}
`;

const Root = styled.div`
	& {
		position: fixed;

		bottom: 0;
		left: 0;
		right: 0;
		top: 0;

		z-index: 1;
	}
`;

const RootSizer = styled.div`
	& {
		box-sizing: border-box;
		padding: 4px;
		pointer-events: none;
		position: absolute;
		visibility: hidden;
	}
`;

const RootPosition = styled.div`
	&& {
		animation: ${RootAnimation} 200ms ease-out both;
		box-sizing: border-box;
		padding: 4px;
		position: absolute;
	}
`;

const RootContent = styled.div<{}>`
	& {
		${StyleCommon.BoxShadow};
		background: ${StyleColor.BackgroundCard};
		border: 1px solid ${StyleColor.Border};
		//border-radius: 4px;
		//padding: 2px;
	}
`;

interface PopupState {
	mode: PopupMode;
	style: CSSProperties;
}

enum PopupMode {
	Hidden = "hidden",
	Sizing = "sizing",
	Showing = "showing",
}

type StateReducer = (state: PopupState, action: StateActionInterface) => PopupState;

enum StateAction {
	ShowSizer = "show-sizer",
	MeasureSizer = "measure-sizer",
	Show = "show",
}

type StateActionInterface =
	| { type: StateAction.ShowSizer }
	| { type: StateAction.MeasureSizer; target: HTMLElement; sizer: HTMLElement }
	| { type: StateAction.Show };

const stateReducer = (state: PopupState, action: StateActionInterface): PopupState => {
	consoleLog("Popup.stateReducer", action.type, { state: state, action: action });
	switch (action.type) {
		case StateAction.ShowSizer: {
			return {
				mode: PopupMode.Sizing,
				style: {},
			};
		}
		case StateAction.MeasureSizer: {
			return {
				mode: PopupMode.Sizing,
				style: getPopupPositionStyle(action.target, action.sizer),
			};
		}
		case StateAction.Show: {
			return {
				...state,
				mode: PopupMode.Showing,
			};
		}
	}
};

interface Props {
	p1: PopupInstruction;
	onClose: () => void;
}

export interface PopupInstruction {
	guid: GUID;
	target: HTMLElement;
	content: PopupContentFunction;
}

export interface PopupContentFunction {
	(p: PopupContentFunctionProps): ReactNode;
}

export interface PopupContentFunctionProps {
	onClose: () => void;
}

export const Popup = (p: Props) => {
	const lc = useContext(LayoutContext); // resize

	const [state, stateDispatch] = useReducer<StateReducer>(stateReducer, {
		mode: PopupMode.Hidden,
		style: {},
	} as PopupState);

	const target = p.p1.target;
	const refSizer = useRef<HTMLDivElement>(null);

	const handleClose = () => {
		p.onClose();
	};

	const content = p.p1.content({
		onClose: handleClose,
	});

	useEffect(() => {
		stateDispatch({ type: StateAction.ShowSizer });
	}, [lc.Dimensions]);

	useEffect(() => {
		if (state.mode == PopupMode.Sizing) {
			stateDispatch({ type: StateAction.MeasureSizer, target: target, sizer: refSizer.current! });
			stateDispatch({ type: StateAction.Show });
		}
	}, [state.mode]);

	return (
		<>
			{createPortal(
				<Root onClick={p.onClose}>
					{(state.mode == PopupMode.Sizing || state.mode == PopupMode.Showing) && (
						<RootSizer ref={refSizer}>
							<RootContent>{content}</RootContent>
						</RootSizer>
					)}
					{state.mode == PopupMode.Showing && (
						<RootPosition style={state.style}>
							<RootContent>{content}</RootContent>
						</RootPosition>
					)}
				</Root>,
				document.body
			)}
		</>
	);
};

export const usePopup = () => {
	const [popupList, setPopupList] = useState<PopupInstruction[]>([]);

	const handleClose = (guid: GUID) => {
		setPopupList((popupList) => popupList.filter((p1) => p1.guid != guid));
	};

	return {
		AddPopup: (p1: PopupInstruction) => {
			setPopupList((popupList) => [p1, ...popupList]);
		},
		Outlet: (
			<>
				{popupList.map((p1) => {
					return <Popup key={p1.guid} p1={p1} onClose={() => handleClose(p1.guid)} />;
				})}
			</>
		),
	};
};
