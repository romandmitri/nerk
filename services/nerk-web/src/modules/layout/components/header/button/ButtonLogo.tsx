import { ButtonColor } from "@/src/common/components/button/ButtonColor";
import { ButtonNavigate } from "@/src/common/components/button/ButtonNavigate";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { getPathTo, RouteKey } from "@/src/entry/router/AppRouter";
import { Logo } from "@/src/modules/branding/Logo";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		//flex: 1;
		flex-direction: row;
		//padding: 4px 0;
		//padding: 6px 0;
		//padding: ${StyleCommon.ModalPadding / 2}px 0;
	}
`;

const RootContent = styled.div`
	& {
	}
`;

interface Props {}

export const ButtonLogo = (p: Props) => {
	return (
		<Root>
			<ButtonNavigate color={ButtonColor.Anchor} pathTo={getPathTo(RouteKey.Home)}>
				<RootContent>
					<Logo />
					{/*<AppVersion />*/}
				</RootContent>
			</ButtonNavigate>
		</Root>
	);
};
