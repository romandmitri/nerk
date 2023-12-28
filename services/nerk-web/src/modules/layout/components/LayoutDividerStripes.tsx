import { StyleColor } from "@/src/common/style/StyleColor";
import { Stripes } from "@/src/modules/branding/Stripes";
import styled from "styled-components";

const Root = styled.div`
	& {
		//border-bottom: 1px dashed ${StyleColor.Border};
		//border-bottom: 2px solid ${StyleColor.Red};
		margin: 4px 0;
	}
`;

interface Props {}

export const LayoutDividerStripes = (p: Props) => {
	return (
		<Root>
			<Stripes size={1} />
		</Root>
	);
};
