import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		font-size: 0.8em;
		flex-direction: row;
		gap: 2px;
	}

	&.clickable {
		cursor: pointer;
	}

	&.clickable:hover span {
		text-decoration: underline;
	}
`;

interface Props {
	children: ReactNode;
	onClick?: () => void;
}

export const CrumbItem = (p: Props) => {
	const isClick = Boolean(p.onClick);

	const handleClick = () => {
		p.onClick?.();
	};

	return (
		<Root className={`${isClick && "clickable"}`} onClick={handleClick}>
			{p.children}
		</Root>
	);
};
