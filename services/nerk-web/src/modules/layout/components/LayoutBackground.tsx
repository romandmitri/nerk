import { Stripes } from "@/src/modules/branding/Stripes";
import styled from "styled-components";

const Root = styled.div`
	& {
		display: flex;
		flex-direction: column;
		position: fixed;
		justify-content: center;
		pointer-events: none;
		z-index: -1;

		top: 0;
		left: 0;
		right: 0;
		bottom: 0;
	}
`;

interface Props {}

export const LayoutBackground = (p: Props) => {
	return null;
	return (
		<Root>
			<Stripes />
		</Root>
	);
};
