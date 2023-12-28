import { StyleColor } from "@/src/common/style/StyleColor";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.a`
	& {
		border-radius: 4px;
		color: ${StyleColor.TextAnchor};
		//font-weight: normal;
		margin: -0.25em;
		padding: 0.25em;
		text-decoration: none;
	}

	&:hover {
		// background: ${StyleColor.TextAnchor};
		color: ${StyleColor.TextAnchor};
		text-decoration: underline;
	}
`;

interface Props {
	children: ReactNode;
	href: string;
	isBlank?: boolean;
}

export const Anchor = (p: Props) => {
	const isBlank = p.isBlank ?? true;
	const target = isBlank ? "_blank" : undefined;
	return (
		<Root href={p.href} target={target}>
			{p.children}
		</Root>
	);
};
