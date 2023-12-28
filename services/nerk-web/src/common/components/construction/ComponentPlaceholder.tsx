import styled from "styled-components";
import { StyleColor } from "@/src/common/style/StyleColor";

const Root = styled.div`
	& {
		background: rgba(0, 0, 0, 0.05);
		border: 1px dashed ${StyleColor.Border};
		font-size: 0.8em;
		padding: 2px 4px;
	}
`;

interface Props {
	name: string;
}

export const ComponentPlaceholder = (p: Props) => {
	return <Root>{p.name}</Root>;
};
