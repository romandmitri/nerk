import { ButtonColor, ButtonColorInfo, getButtonColorInfo } from "@/src/common/components/button/ButtonColor";
import { usePopup } from "@/src/common/components/popup/Popup";
import { Tooltip } from "@/src/common/components/tooltip/Tooltip";
import { generateGuid } from "@/src/common/utility/guid/GUID";
import { LayoutContext } from "@/src/modules/layout/context/LayoutProvider";
import { MouseEvent, MouseEventHandler, ReactNode, useContext, useRef } from "react";
import styled, { css } from "styled-components";

export const ButtonIconRoot = styled.button<{
	$info: ButtonColorInfo;
	$isCaps: boolean;
	$isHoverSupport: boolean;
}>`
	&,
	&.disabled,
	&:focus,
	&:hover {
		background: transparent;
		border: 1px solid transparent;
		border-radius: 4px;
		box-sizing: border-box;
		cursor: pointer;
		display: block;
		font-size: 0.8em;
		//font-weight: lighter;
		font-weight: normal;
		margin: 0;
		outline: none;
		padding: 0.25em;
		position: relative;
		text-transform: ${(p) => (p.$isCaps ? "uppercase" : "none")};
		transition-duration: 200ms;
		transition-property: background, border, color, opacity;

		${(p) => p.$info.CssRest};
	}

	&.disabled {
		cursor: inherit;
		opacity: 0.5;
	}

	&.focus,
	&.active {
		${(p) => p.$info.CssActive};
	}

	${(p) => {
		if (p.$isHoverSupport) {
			return css`
				//&:focus,
				&:hover {
					${p.$info.CssActive};
				}
			`;
		}
	}}
`;

const RootContent = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		gap: 0.25em;
		white-space: inherit;
		word-break: inherit;
	}

	& svg {
		//font-size: 0.8em;
	}

	& span {
		display: block;
	}

	& span:first-child {
		padding-left: 0.25em;
	}

	& span:last-child {
		padding-right: 0.25em;
	}
`;

const RootPopup = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 4px;
		min-width: 12ch;
		white-space: nowrap;
	}
`;

interface Props {
	color?: ButtonColor;
	children: ReactNode;
	isActive?: boolean;
	isCaps?: boolean;
	isBubble?: boolean;
	isDisabled?: boolean;
	isLoading?: boolean;
	isSubmit?: boolean;
	onClick?: MouseEventHandler;
	onClickPopup?: () => ReactNode;
	tooltip?: () => ReactNode;
}

export const ButtonIcon = (p: Props) => {
	const lc = useContext(LayoutContext);
	const po = usePopup();

	const color = p.color ?? ButtonColor.Text;
	const colorInfo = getButtonColorInfo(color);

	const isActive = Boolean(p.isActive);
	const isCaps = p.isCaps ?? false;
	const isBubble = p.isBubble ?? true;
	const isLoading = Boolean(p.isLoading);
	const isDisabled = Boolean(p.isDisabled) || isLoading;
	const isHoverSupport = !lc.IsTouch;

	const refButton = useRef<HTMLButtonElement>(null);

	const handleClick = (e: MouseEvent<HTMLButtonElement>) => {
		if (!isBubble) {
			e.stopPropagation();
		}
		if (isDisabled) {
			return;
		}
		if (p.onClick) {
			p.onClick(e);
		}
		if (p.onClickPopup) {
			po.AddPopup({
				guid: generateGuid(),
				target: refButton.current!,
				content: (p1) => {
					return <RootPopup>{p.onClickPopup!()}</RootPopup>;
				},
			});
		}
	};

	return (
		<>
			<Tooltip
				//
				tooltip={p.tooltip}
				tooltipColor={colorInfo.ColorTooltip}
			>
				<ButtonIconRoot
					className={`${isActive && "active"} ${isDisabled && "disabled"} ${isLoading && "loading"}`}
					$info={colorInfo}
					$isCaps={isCaps}
					$isHoverSupport={isHoverSupport}
					onClick={handleClick}
					ref={refButton}
					// tabIndex={-1}
					type={p.isSubmit ? "submit" : "button"}
				>
					<RootContent>{p.children}</RootContent>
				</ButtonIconRoot>
			</Tooltip>
			{po.Outlet}
		</>
	);
};
