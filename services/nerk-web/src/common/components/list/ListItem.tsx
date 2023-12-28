import { ListContext } from "@/src/common/components/list/List";
import { Symbol, SymbolIcon } from "@/src/common/components/symbol/Symbol";
import { StyleColor } from "@/src/common/style/StyleColor";
import { ReactNode, useContext } from "react";
import styled from "styled-components";

const Root = styled.ul`
	& {
		align-items: start;
		display: flex;
		flex-direction: row;
		gap: 4px;
	}
`;

const RootContent = styled.ul`
	& {
		//border-bottom: 1px dashed ${StyleColor.Blue};
		flex: 1;
	}
`;

interface Props {
	icon?: SymbolIcon;
	iconColor?: StyleColor;
	children?: ReactNode;
}

export const ListItem = (p: Props) => {
	const lc = useContext(ListContext);
	const icon = p.icon ?? lc.Icon ?? "chevron_right";
	const iconColor = p.iconColor ?? lc.IconColor ?? undefined;
	return (
		<Root>
			<Symbol icon={icon} color={iconColor} />
			<RootContent>{p.children}</RootContent>
		</Root>
	);
};
