import { Symbol, SymbolIcon } from "@/src/common/components/symbol/Symbol";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		font-size: 1.4em;
	}
`;

const RootContent = styled.div`
	& {
	}
`;

interface Props {
	children?: ReactNode;
	symbol?: SymbolIcon;
}

export const PanelTitle = (p: Props) => {
	return (
		<Root>
			<Symbol icon={p.symbol} />
			<h2>{p.children}</h2>
		</Root>
	);
};
