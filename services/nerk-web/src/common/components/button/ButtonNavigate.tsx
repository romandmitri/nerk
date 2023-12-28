import { ButtonColor, ButtonColorInfo, getButtonColorInfo } from "@/src/common/components/button/ButtonColor";
import { Tooltip } from "@/src/common/components/tooltip/Tooltip";
import { consoleLog } from "@/src/common/utility/log/Log";
import { LayoutContext } from "@/src/modules/layout/context/LayoutProvider";
import { MouseEvent, ReactNode, useContext } from "react";
import { useNavigate } from "react-router";
import styled, { css } from "styled-components";

const Root = styled.a<{
	$info: ButtonColorInfo;
	$isCaps: boolean;
	$isHoverSupport: boolean;
}>`
	&,
	&.disabled,
	&:focus,
	&:hover {
		background: transparent;
		border: none;
		border-radius: 4px;
		cursor: pointer;
		display: block;
		//display: inline-block;
		font-size: 0.8em;
		font-weight: normal;
		margin: 0;
		outline: none;
		//padding: 0;
		//padding: 2px;
		padding: 0.25em;
		text-decoration: none;
		text-transform: ${(p) => (p.$isCaps ? "uppercase" : "none")};

		${(p) => p.$info.CssRest};
	}

	&.disabled {
		cursor: inherit;
		opacity: 0.5;
	}

	&.active {
		${(p) => p.$info.CssActive};
	}

	${(p) => {
		if (p.$isHoverSupport) {
			return css`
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
		gap: 2px;
		white-space: inherit;
		word-break: inherit;
	}

	& svg {
		font-size: 18px;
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

interface Props {
	color?: ButtonColor;
	children: ReactNode;
	isActive?: boolean;
	isCaps?: boolean;
	isDownload?: boolean;
	isDisabled?: boolean;
	isNewTab?: boolean;
	isSubmit?: boolean;
	pathTo: string;
	tooltip?: () => ReactNode;
}

export const ButtonNavigate = (p: Props) => {
	const lc = useContext(LayoutContext);
	const navigate = useNavigate();

	const color = p.color ?? ButtonColor.Text;
	const colorInfo = getButtonColorInfo(color);

	const isActive = Boolean(p.isActive);
	const isCaps = p.isCaps ?? false;
	const isDisabled = Boolean(p.isDisabled);
	const isHoverSupport = !lc.IsTouch;

	const classNames: string[] = [];
	isActive && classNames.push("active");
	isDisabled && classNames.push("disabled");

	const handleClick = (e: MouseEvent<HTMLAnchorElement>) => {
		consoleLog("ButtonNavigate.handleClick", e);
		if (isDisabled) {
			e.preventDefault();
			return;
		}
		const isNewTab = e.ctrlKey || p.isNewTab;
		if (!isNewTab) {
			e.preventDefault();
			navigate(p.pathTo);
		}
	};

	return (
		<Tooltip tooltip={p.tooltip} tooltipColor={colorInfo.ColorTooltip}>
			<Root
				className={classNames.join(" ")}
				download={p.isDownload}
				href={isDisabled ? undefined : p.pathTo}
				// href={Config.UrlPath + p.pathTo}
				$info={colorInfo}
				$isCaps={isCaps}
				$isHoverSupport={isHoverSupport}
				onClick={handleClick}
				target={p.isNewTab ? "_blank" : undefined}
				type={p.isSubmit ? "submit" : "button"}
			>
				<RootContent>{p.children}</RootContent>
			</Root>
		</Tooltip>
	);
};
