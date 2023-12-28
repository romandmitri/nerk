import { CrumbListItem } from "@/src/common/components/crumb/CrumbListItem";
import { generateGuid } from "@/src/common/utility/guid/GUID";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		flex-wrap: wrap;
		//gap: 4px;
		//margin: 4px 0;
	}
`;

interface Props {
	children: ReactNode[];
}

export const CrumbList = (p: Props) => {
	const cLength = p.children.length;
	return (
		<Root>
			{p.children.map((c, cIndex) => {
				const isLast = cIndex == cLength - 1;
				return <CrumbListItem key={generateGuid()} crumb={c} isLast={isLast} />;
			})}
		</Root>
	);
};
