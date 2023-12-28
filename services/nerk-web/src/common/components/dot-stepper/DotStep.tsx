import { ButtonColor } from "@/src/common/components/button/ButtonColor";
import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { Symbol } from "@/src/common/components/symbol/Symbol";

interface Props {
	isActive: boolean;
	onClick: () => void;
}

export const DotStep = (p: Props) => {
	return (
		<ButtonIcon color={ButtonColor.Text} onClick={p.onClick}>
			{!p.isActive && <Symbol icon={"radio_button_unchecked"} />}
			{p.isActive && <Symbol icon={"radio_button_checked"} />}
		</ButtonIcon>
	);
};
