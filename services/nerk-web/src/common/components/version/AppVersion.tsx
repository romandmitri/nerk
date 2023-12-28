import { Anchor } from "@/src/common/components/anchor/Anchor";
import { Config } from "@/src/common/config/Config";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { useContext } from "react";
import styled from "styled-components";

const Root = styled.p`
	& {
	}

	&.small {
		font-size: 0.6em;
		//font-weight: normal;
		//opacity: 0.5;
	}
`;

interface Props {
	isCommit?: boolean;
	isSmall?: boolean;
}

export const AppVersion = (p: Props) => {
	const tc = useContext(TranslationContext);

	const version = "v" + Config.AppVersion;
	const commit = Config.GitCommitShort;
	const href = "https://gitlab.com/romandmitri/yardie/-/commits/" + commit;

	const isCommit = p.isCommit ?? commit != "";
	const isSmall = p.isSmall ?? false;

	return (
		<Root className={`AppVersion ${isSmall && "small"}`}>
			{!isCommit && <span>{version}</span>}
			{isCommit &&
				tc.TranslateLater("{version} ({commit})", {
					version: version,
					commit: <Anchor href={href}>{commit}</Anchor>,
				})}
		</Root>
	);
};
