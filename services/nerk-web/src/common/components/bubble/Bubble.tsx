import styled from "styled-components";
import { StyleColor } from "@/src/common/style/StyleColor";
import { getNumberHuman } from "@/src/common/utility/number/Number";

const Root = styled.div`
	& {
		align-items: center;
		//background: ${StyleColor.Border};
		//border: 1px solid ${StyleColor.Border};
		//border-radius: 1em;
		// color: ${StyleColor.Text};
		display: flex;
		//font-size: 0.8em;
		//font-weight: bold;
		justify-content: center;
		line-height: 1;
		height: 1.5em;
		padding: 0 2px;
		//min-width: 1.5em;
		position: relative;
	}
`;

const RootValue = styled.div`
	& {
		position: relative;
		//top: 0.2ch;
	}
`;

interface Props {
	isShowEmpty?: boolean;
	isLimit?: boolean;
	value: number;
}

export const Bubble = (p: Props) => {
	if (p.value == 0 && !p.isShowEmpty) {
		return false;
	}

	let v = getNumberHuman(p.value);
	if (p.isLimit && p.value > 9) {
		v = "9+";
	}
	return (
		<Root>
			<RootValue>{v}</RootValue>
		</Root>
	);
};
