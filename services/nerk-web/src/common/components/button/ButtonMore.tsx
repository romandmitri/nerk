import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { Symbol } from "@/src/common/components/symbol/Symbol";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { ReactNode, useContext } from "react";

interface Props {
	content?: () => ReactNode;
}

export const ButtonMore = (p: Props) => {
	const tc = useContext(TranslationContext);
	return (
		<ButtonIcon tooltip={() => tc.Translate("button_more_tooltip")} onClickPopup={p.content}>
			<Symbol icon={"menu"} />
		</ButtonIcon>
	);
};
