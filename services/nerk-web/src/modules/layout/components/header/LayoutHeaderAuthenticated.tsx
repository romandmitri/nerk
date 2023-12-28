import { AppVersion } from "@/src/common/components/version/AppVersion";
import { StyleProvider } from "@/src/common/style/StyleProvider";
import { ButtonAccount } from "@/src/modules/layout/components/header/button/ButtonAccount";
import { ButtonLanguage } from "@/src/modules/layout/components/header/button/ButtonLanguage";
import { ButtonListNavigation } from "@/src/modules/layout/components/header/button/ButtonListNavigation";
import { ButtonLogo } from "@/src/modules/layout/components/header/button/ButtonLogo";
import { ButtonRow } from "@/src/modules/layout/components/header/button/ButtonRow";
import { LayoutHeader } from "@/src/modules/layout/components/header/LayoutHeader";
import { ReactNode } from "react";

interface Props {
	isLogo?: boolean;
	contentLeft?: ReactNode;
	contentCenter?: ReactNode;
	contentRight?: ReactNode;
}

export const LayoutHeaderAuthenticated = (p: Props) => {
	const isLogo = p.isLogo ?? true;
	return (
		<StyleProvider isInverted={false}>
			<LayoutHeader
				//
				contentLeft={
					<>
						{p.contentLeft}
						{isLogo && <ButtonLogo />}
					</>
				}
				contentCenter={
					<>
						<ButtonRow>
							<ButtonListNavigation />
							{p.contentCenter}
						</ButtonRow>
					</>
				}
				contentRight={
					<>
						{p.contentRight}
						<ButtonRow>
							<AppVersion isSmall isCommit={false} />
							<ButtonLanguage />
							<ButtonAccount />
						</ButtonRow>
					</>
				}
			/>
		</StyleProvider>
	);
};
