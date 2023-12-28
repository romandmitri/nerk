import { StyleColor } from "@/src/common/style/StyleColor";
import { getDateAsDate, getDateAsTime } from "@/src/common/utility/time/Date";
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
	date: Date;
	hint?: ReactNode;
	isDate?: boolean;
	isTime?: boolean;
}

export const DateStamp = (p: Props) => {
	const isDate = p.isDate ?? true;
	const isTime = p.isTime ?? true;
	return (
		<Root>
			{p.hint && <RootHint>{p.hint}</RootHint>}
			{isDate && <div>{getDateAsDate(p.date)}</div>}
			{isTime && <div>{getDateAsTime(p.date)}</div>}
		</Root>
	);
};
