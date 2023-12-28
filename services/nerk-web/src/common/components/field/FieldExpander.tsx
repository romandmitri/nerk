import { FieldLabel } from "@/src/common/components/field/FieldLabel";
import { Spacer } from "@/src/common/components/layout/Spacer";
import { Symbol } from "@/src/common/components/symbol/Symbol";
import { StyleColor } from "@/src/common/style/StyleColor";
import { ReactNode, useState } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		border: 1px dashed ${StyleColor.Border};
		border-radius: 4px;
		overflow: hidden;
	}

	&.expanded {
		//border: 1px solid ${StyleColor.Border};
		padding: 8px;
	}
`;

const RootHeader = styled.div`
	& {
		cursor: pointer;
		display: flex;
		flex: 1;
		flex-direction: row;
		gap: 4px;
		padding: 4px;
	}

	&:hover {
		background: ${StyleColor.FieldHighlight};
	}

	${Root}.expanded & {
		border-radius: 4px;
		margin: -2px;
		margin-bottom: 6px;
	}
`;

const RootContent = styled.div`
	& {
		display: none;
	}

	${Root}.expanded & {
		display: block;
	}
`;

interface Props {
	header?: ReactNode;
	children?: ReactNode;
	isExpanded?: boolean;
}

export const FieldExpander = (p: Props) => {
	const [isExpanded, setIsExpanded] = useState<boolean>(p.isExpanded ?? false);
	return (
		<Root className={`${isExpanded && "expanded"}`}>
			<FieldLabel>
				<RootHeader onClick={() => setIsExpanded(!isExpanded)}>
					{p.header}
					<Spacer />
					{!isExpanded && <Symbol icon={"chevron_right"} />}
					{isExpanded && <Symbol icon={"expand_more"} />}
				</RootHeader>
			</FieldLabel>
			<RootContent>{p.children}</RootContent>
		</Root>
	);
};
