import { AlertItem } from "@/src/common/components/alert/component/AlertItem";
import { AlertInstruction } from "@/src/common/components/alert/type/AlertInstruction";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { GUID } from "@/src/common/utility/guid/GUID";
import styled from "styled-components";

const Root = styled.div`
	& {
		display: flex;
		justify-content: center;
		pointer-events: none;
		position: fixed;
		left: 0;
		right: 0;
		top: 0;
		z-index: 2;
	}
`;

const RootContent = styled.div`
	& {
		${StyleCommon.LayoutWidth};
		align-items: center;
		display: flex;
		flex-direction: column;
		gap: 4px;
		margin: 12px;
	}
`;

interface Props {
	items: AlertInstruction[];
	onItemClose: (id: GUID) => void;
}

export const AlertList = (p: Props) => {
	return (
		<Root>
			<RootContent>
				{p.items.map((item) => (
					<AlertItem key={item.guid} item={item} onItemClose={p.onItemClose} />
				))}
			</RootContent>
		</Root>
	);
};
