import { ButtonListMenu } from "@/src/modules/layout/components/header/button/ButtonListMenu";
import { LayoutDividerStripes } from "@/src/modules/layout/components/LayoutDividerStripes";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 80px;
		padding: 4px;
		white-space: nowrap;
	}
`;

interface Props {}

export const ButtonHelpMenu = (p: Props) => {
	return (
		<Root>
			<LayoutDividerStripes />
			<ButtonListMenu />
		</Root>
	);
};
