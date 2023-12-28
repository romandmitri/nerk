import { StyleCommon } from "@/src/common/style/StyleCommon";
import { ButtonListMenu } from "@/src/modules/layout/components/header/button/ButtonListMenu";
import { ButtonLogout } from "@/src/modules/layout/components/header/button/ButtonLogout";
import { AccountMenuHeader } from "@/src/modules/layout/components/header/menu/AccountMenuHeader";
import { LayoutDivider } from "@/src/modules/layout/components/LayoutDivider";
import { CurrentUserContext } from "@/src/modules/user/context/CurrentUserProvider";
import { useContext } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 24ch;
		padding: ${StyleCommon.ModalPadding / 2}px;
		white-space: nowrap;
	}
`;

const RootContent = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
`;

interface Props {}

export const AccountMenu = (p: Props) => {
	const uc = useContext(CurrentUserContext);

	return (
		<Root>
			<AccountMenuHeader />
			<RootContent>
				<ButtonListMenu />
				<LayoutDivider />
				<ButtonLogout />
			</RootContent>
		</Root>
	);
};
