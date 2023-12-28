import { Config } from "@/src/common/config/Config";
import { MouseEvent, ReactNode } from "react";
import { useNavigate } from "react-router";
import styled from "styled-components";

const Root = styled.a`
	&,
	&:focus,
	&:hover {
		align-items: center;
		cursor: pointer;
		display: flex;
		flex-direction: row;
		font-weight: 400;
		gap: 2px;
	}

	&:hover {
		text-decoration: underline;
	}
`;

interface Props {
	children: ReactNode;
	isCaps?: boolean;
	isDisabled?: boolean;
	isNewTab?: boolean;
	isSubmit?: boolean;
	pathTo: string;
}

export const CrumbAnchor = (p: Props) => {
	const navigate = useNavigate();

	const handleClick = (e: MouseEvent<HTMLAnchorElement>) => {
		const isNewTab = e.ctrlKey || p.isNewTab;
		if (!isNewTab) {
			e.preventDefault();
			navigate(p.pathTo);
		}
	};
	return (
		<Root href={Config.UrlPath + p.pathTo} onClick={handleClick} target={p.isNewTab ? "_blank" : undefined} type={p.isSubmit ? "submit" : "button"}>
			{p.children}
		</Root>
	);
};
