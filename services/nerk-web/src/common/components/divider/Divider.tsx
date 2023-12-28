import styled from "styled-components";
import { StyleColor } from "@/src/common/style/StyleColor";

const Root = styled.div`
	& {
		padding: 12px 0;
	}
`;

const RootDivider = styled.div`
	& {
		border-top: 1px solid ${StyleColor.Border};
	}
`;

interface Props {}

export const Divider = (p: Props) => {
	return (
		<Root>
			<RootDivider />
		</Root>
	);
};
