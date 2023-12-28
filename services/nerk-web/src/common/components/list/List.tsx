import { SymbolIcon } from "@/src/common/components/symbol/Symbol";
import { StyleColor } from "@/src/common/style/StyleColor";
import { createContext, ReactNode } from "react";
import styled from "styled-components";

export interface ListProviderInterface {
	Icon?: SymbolIcon;
	IconColor?: StyleColor | string;
}

export const ListContext = createContext<ListProviderInterface>({
	Icon: undefined,
	IconColor: undefined,
});

const Root = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
`;

interface Props {
	children?: ReactNode;
	icon?: SymbolIcon;
	iconColor?: StyleColor;
}

export const List = (p: Props) => {
	const context: ListProviderInterface = {
		Icon: p.icon,
		IconColor: p.iconColor,
	};
	return (
		<ListContext.Provider value={context}>
			<Root>{p.children}</Root>
		</ListContext.Provider>
	);
};
