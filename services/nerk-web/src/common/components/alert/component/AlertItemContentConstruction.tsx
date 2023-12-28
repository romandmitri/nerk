import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.article`
	& {
		display: flex;
		flex-direction: column;
		text-align: left;
	}
`;

const RootHeader = styled.header`
	& {
		font-size: 0.7em;
		font-weight: bolder;
		text-transform: uppercase;
	}
`;

const RootContent = styled.section`
	& {
		text-align: left;
	}
`;

interface Props {
	title?: string;
	children: ReactNode;
}

export const AlertItemContentConstruction = (p: Props) => {
	return (
		<Root>
			{p.title && <RootHeader>{p.title}</RootHeader>}
			<RootContent>{p.children}</RootContent>
		</Root>
	);
};
