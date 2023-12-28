import { Logo } from "@/src/modules/branding/Logo";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
`;

interface Props {}

export const LoginHeader = (p: Props) => {
	return (
		<Root>
			<Logo height={48} />
			{/*<Slogan />*/}
			{/*<Features />*/}
		</Root>
	);
};
