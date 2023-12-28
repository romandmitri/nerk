import { MouseEvent, ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div<{
	$isGap?: boolean;
}>`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		flex-wrap: wrap;
		gap: ${(p) => (p.$isGap ? "2px" : "initial")};
	}

	&:empty {
		display: none;
	}
`;

interface Props {
	children?: ReactNode;
	className?: string; // for styled(LayoutToolbar)
	isGap?: boolean;
}

export const LayoutToolbar = (p: Props) => {
	const handleClick = async (e: MouseEvent<HTMLDivElement>) => {
		// TODO: reidenzon - Calling e.PreventDefault will prevent {@link ButtonNavigate} from following links!
		// e.preventDefault();
		e.stopPropagation();
	};
	return (
		<Root
			//
			className={p.className}
			$isGap={p.isGap}
			onClick={handleClick}
		>
			{p.children}
		</Root>
	);
};

export const LayoutToolbarWithHover = (parent: any) => styled(LayoutToolbar)`
	& {
		opacity: 0.1;
	}

	${parent}:hover & {
		opacity: 1;
	}
`;
