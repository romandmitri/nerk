import { RouteLayoutProps } from "@/src/entry/router/AppRouter";
import { LayoutBasic } from "@/src/modules/layout/LayoutBasic";
import { LoginEmail } from "@/src/modules/user/layout/user-login/LoginEmail";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex: 0.8;
		flex-direction: column;
		gap: 18px;
		justify-content: center;
		padding: 24px;
	}
`;

export const LayoutUserLogin = (p: RouteLayoutProps) => {
	return (
		<LayoutBasic>
			<Root>
				{/*<LoginHeader />*/}
				{/*<LoginBasic />*/}
				<LoginEmail />
				{/*<LoginDivider />*/}
				{/*<LoginDemo />*/}
				{/*<LoginAlternatives />*/}
			</Root>
		</LayoutBasic>
	);
};
