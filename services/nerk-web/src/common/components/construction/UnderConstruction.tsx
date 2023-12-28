import { Symbol } from "@/src/common/components/symbol/Symbol";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		gap: 4px;
	}
`;

interface Props {}

export const UnderConstruction = (p: Props) => {
	return (
		<Root>
			<Symbol icon={"construction"} />
			<span>Under construction...</span>
		</Root>
	);
};
