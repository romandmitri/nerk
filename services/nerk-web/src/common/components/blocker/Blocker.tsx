import { Logo } from "@/src/modules/branding/Logo";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: column;
		flex: 1;
		gap: 12px;
		justify-content: center;
	}

	& svg {
		display: block;
	}
`;

const RootLogo = styled.div`
	& {
		font-size: 1.4em;
	}
`;

const RootIndicator = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		gap: 4px;
	}
`;

interface Props {}

export const Blocker = (p: Props) => {
	return (
		<Root>
			<RootLogo>
				{/*<ButtonLogo />*/}
				<Logo />
			</RootLogo>
			<RootIndicator>
				<span>Go away, peasant!</span>
			</RootIndicator>
		</Root>
	);
};
