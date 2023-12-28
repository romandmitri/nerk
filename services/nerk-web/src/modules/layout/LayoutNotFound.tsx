import { RouteLayoutProps } from "@/src/entry/router/AppRouter";
import { LayoutAuthenticated } from "@/src/modules/layout/LayoutAuthenticated";
import styled from "styled-components";

const Root = styled.div`
	& {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: 12px;
		padding: 4px;
	}
`;

export const LayoutNotFound = (p: RouteLayoutProps) => {
	return (
		<LayoutAuthenticated>
			<Root>
				<h1>404</h1>
				<p>Looking for something?!</p>
			</Root>
		</LayoutAuthenticated>
	);
};
