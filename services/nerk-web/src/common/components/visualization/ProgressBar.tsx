import { StyleColor } from "@/src/common/style/StyleColor";
import styled from "styled-components";

const Root = styled.div`
	& {
		background: ${StyleColor.FieldHighlight};
		// background: ${StyleColor.Text};
		border: 1px solid ${StyleColor.Border};
		//border-radius: 4px;
		display: flex;
		flex: 1;
		overflow: hidden;
	}
`;

const RootIndicator = styled.div`
	& {
		background: ${StyleColor.Green};
		padding: 4px 0;
	}
`;

interface Props {
	min?: number;
	max?: number;
	value: number;
}

export const ProgressBar = (p: Props) => {
	const min = p.min ?? 0;
	const max = p.max ?? 100;
	const value = p.value ?? 0;
	const percentage = (value - min) / (max - min);
	return (
		<Root>
			<RootIndicator style={{ width: `${percentage * 100}%` }} />
		</Root>
	);
};
