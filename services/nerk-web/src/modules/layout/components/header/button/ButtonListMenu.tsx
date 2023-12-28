import { ButtonColor } from "@/src/common/components/button/ButtonColor";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { AppRouterContext } from "@/src/entry/router/AppRouterProvider";
import { LayoutDivider } from "@/src/modules/layout/components/LayoutDivider";
import { CurrentUserContext } from "@/src/modules/user/context/CurrentUserProvider";
import { useContext } from "react";

interface Props {}

export const ButtonListMenu = (p: Props) => {
	const uc = useContext(CurrentUserContext);
	const tc = useContext(TranslationContext);
	const rc = useContext(AppRouterContext);

	const color = ButtonColor.SelectItem;

	return (
		<>
			{!uc.IsAuthenticated && (
				<>
					<LayoutDivider />
				</>
			)}
		</>
	);
};
