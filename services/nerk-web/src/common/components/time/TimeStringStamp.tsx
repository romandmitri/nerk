import { StyleColor } from "@/src/common/style/StyleColor";
import { getTimeStringAsDate, getTimeStringAsTime, TimeString } from "@/src/common/utility/time/TimeString";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: start;
		display: flex;
		flex-direction: row;
		font-size: 0.8em;
		gap: 4px;
	}
`;

const RootHint = styled.div`
	& {
		color: ${StyleColor.TextDim};
	}
`;

interface Props {
	date: TimeString;
	hint?: ReactNode;
	isDate?: boolean;
	isTime?: boolean;
}

export const TimeStringStamp = (p: Props) => {
	const isDate = p.isDate ?? true;
	const isTime = p.isTime ?? true;
	return (
		<Root>
			{p.hint && <RootHint>{p.hint}</RootHint>}
			{isDate && <div>{getTimeStringAsDate(p.date)}</div>}
			{isTime && <div>{getTimeStringAsTime(p.date)}</div>}
		</Root>
	);
};
