import { ButtonColor } from "@/src/common/components/button/ButtonColor";
import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { SelectOption } from "@/src/common/utility/option/SelectOption";

interface Props {
	onClick: (o: SelectOption<any>) => void;
	option: SelectOption<any>;
}

export const FormikSelectSingleItem = (p: Props) => {
	return (
		<ButtonIcon color={ButtonColor.SelectItem} onClick={() => p.onClick(p.option)}>
			{p.option.content}
		</ButtonIcon>
	);
};
