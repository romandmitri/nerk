import { AppVersion } from "@/src/common/components/version/AppVersion";
import { StyleProvider } from "@/src/common/style/StyleProvider";
import { ButtonHelp } from "@/src/modules/layout/components/header/button/ButtonHelp";
import { ButtonLanguage } from "@/src/modules/layout/components/header/button/ButtonLanguage";
import { ButtonLogo } from "@/src/modules/layout/components/header/button/ButtonLogo";
import { ButtonRow } from "@/src/modules/layout/components/header/button/ButtonRow";
import { LayoutHeader } from "@/src/modules/layout/components/header/LayoutHeader";
import { ReactNode } from "react";

interface Props {
	contentLeft?: ReactNode;
	contentCenter?: ReactNode;
	contentRight?: ReactNode;
}

export const LayoutHeaderBasic = (p: Props) => {
	return (
		<StyleProvider isInverted={false}>
			<LayoutHeader
				//
				contentLeft={
					<>
						{p.contentLeft}
						<ButtonLogo />
					</>
				}
				contentCenter={
					<>
						{p.contentCenter}
						<ButtonRow>{/*<ButtonListNavigation />*/}</ButtonRow>
					</>
				}
				contentRight={
					<>
						{p.contentRight}
						<ButtonRow>
							<AppVersion isSmall isCommit={false} />
							<ButtonLanguage />
							<ButtonHelp />
						</ButtonRow>
					</>
				}
			/>
		</StyleProvider>
	);
};
