import { ButtonColor } from "@/src/common/components/button/ButtonColor";
import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { FormikSelectSinglePopup } from "@/src/common/components/formik/field/select-single/FormikSelectSinglePopup";
import { FormikField } from "@/src/common/components/formik/FormikField";
import { Spacer } from "@/src/common/components/layout/Spacer";
import { Symbol, SymbolIcon } from "@/src/common/components/symbol/Symbol";
import { StyleColor } from "@/src/common/style/StyleColor";
import { SelectOption } from "@/src/common/utility/option/SelectOption";
import { useField, useFormikContext } from "formik";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: stretch;
		//border-radius: 4px;
		display: flex;
		flex: 1;
		flex-direction: column;
		//gap: 4px;
	}

	&:hover {
		//border-color: ${StyleColor.FieldBorder};
		//border-color: ${StyleColor.CardBorder};
	}
`;

interface Props {
	description?: ReactNode;
	label?: ReactNode;
	filter?: (o: SelectOption<any>, f: string) => boolean;
	icon?: SymbolIcon;
	isDisabled?: boolean;
	isSubmit?: boolean;
	name: string;
	nullContent?: ReactNode;
	options: SelectOption<any>[];
}

export const FormikSelectSingle = (p: Props) => {
	const formik = useFormikContext();
	const [field, meta, helpers] = useField(p.name);

	const optionList = p.options;
	const optionSelected = optionList.find((o) => o.value == meta.value) ?? {
		value: undefined,
		content: p.nullContent ?? "--",
	};

	const handleClick = async (o: SelectOption<any>) => {
		await helpers.setValue(o.value);
		if (p.isSubmit) {
			formik.handleSubmit();
		}
	};

	return (
		<FormikField label={p.label} description={p.description} name={p.name}>
			<Root>
				<ButtonIcon
					// color={ButtonColor.Blank}
					color={ButtonColor.SelectDropdown}
					isDisabled={p.isDisabled}
					onClickPopup={() => (
						<FormikSelectSinglePopup
							//
							filter={p.filter}
							onClick={handleClick}
							options={optionList}
						/>
					)}
				>
					{optionSelected.content}
					<Spacer />
					<Symbol icon={p.icon ?? "expand_more"} />
				</ButtonIcon>
			</Root>
		</FormikField>
	);
};
