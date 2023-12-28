import { ButtonColor } from "@/src/common/components/button/ButtonColor";
import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { Symbol } from "@/src/common/components/symbol/Symbol";
import { StyleContext } from "@/src/common/style/StyleProvider";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { ButtonHelpMenu } from "@/src/modules/layout/components/header/menu/ButtonHelpMenu";
import { useContext } from "react";

interface Props {}

export const ButtonHelp = (p: Props) => {
	const tc = useContext(TranslationContext);
	const st = useContext(StyleContext);
	const color = st.IsInverted ? ButtonColor.TextInverted : ButtonColor.Text;
	return (
		<ButtonIcon
			//
			color={color}
			onClickPopup={() => <ButtonHelpMenu />}
		>
			{/*<Symbol icon={"expand_circle_down"} />*/}
			{/*<Symbol icon={"network_node"} />*/}
			{/*<Symbol icon={"menu"} />*/}
			<Symbol icon={"help"} />
			{/*<Symbol icon={"info"} />*/}
			<span>{tc.Translate("button_help")}</span>
		</ButtonIcon>
	);
};
