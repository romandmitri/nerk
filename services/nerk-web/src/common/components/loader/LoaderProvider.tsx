import { GridRow } from "@/src/common/components/grid/GridRow";
import { Symbol } from "@/src/common/components/symbol/Symbol";
import { AppVersion } from "@/src/common/components/version/AppVersion";
import { StyleColor } from "@/src/common/style/StyleColor";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { Logo } from "@/src/modules/branding/Logo";
import { ReactNode, useContext, useEffect, useState } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		background: ${StyleColor.BackgroundPaper};
		display: flex;
		flex-direction: column;
		flex: 1;
		gap: 12px;
		justify-content: center;
	}

	& svg {
		display: block;
	}
`;

const RootLogo = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
`;

const RootStripes = styled.div`
	& {
		width: 240px;
	}
`;

const RootNote = styled.div`
	& {
		font-family: "Roboto Mono", monospace;
		font-size: 0.8em;
	}
`;

const RootHint = styled.div<{
	$isVisible: boolean;
}>`
	& {
		color: ${StyleColor.TextDim};
		visibility: ${(p) => (p.$isVisible ? "visible" : "hidden")};
	}
`;

interface Props {
	note?: ReactNode;
}

export const LoaderProvider = (p: Props) => {
	const tc = useContext(TranslationContext);
	const [isHint, setIsHint] = useState<boolean>(false);

	useEffect(() => {
		const t = setTimeout(() => setIsHint(true), 2000);
		return () => clearTimeout(t);
	}, []);

	return (
		<Root>
			<Logo height={48} />
			{/*{p.note && <RootNote>{p.note}</RootNote>}*/}
			<AppVersion />
			<GridRow>
				<Symbol icon={"sync"} />
				{/*<Symbol icon={"sync_problem"} />*/}
				<span>{tc.Translate("loading")}</span>
			</GridRow>
			<RootHint $isVisible={isHint}>...try reload?!</RootHint>
		</Root>
	);
};
