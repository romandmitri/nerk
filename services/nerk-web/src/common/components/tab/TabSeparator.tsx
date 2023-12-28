import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import styled from "styled-components";

const Root = styled.div`
	& {
		//border-bottom: 1px solid ${StyleColor.Border};
		min-width: 1px;
		//min-width: 4px;
		// min-width: ${StyleCommon.ModalPadding / 2}px;
	}
`;

interface Props {}

export const TabSeparator = (p: Props) => {
	return <Root></Root>;
};
