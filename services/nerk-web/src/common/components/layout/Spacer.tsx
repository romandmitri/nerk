import styled from "styled-components";

const Root = styled.div`
	& {
		flex: 1;
	}
`;

interface Props {}

export const Spacer = (p: Props) => {
	return <Root />;
};
