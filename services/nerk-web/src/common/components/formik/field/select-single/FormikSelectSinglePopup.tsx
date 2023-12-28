import { FormikInputText } from "@/src/common/components/formik/field/FormikInputText";
import { FormikSelectSingleItem } from "@/src/common/components/formik/field/select-single/FormikSelectSingleItem";
import { SelectOption } from "@/src/common/utility/option/SelectOption";
import { FormikProvider, useFormik, useFormikContext } from "formik";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
`;

const RootScroll = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex-direction: column;
		max-height: 24em;
		overflow: auto;
	}
`;

interface State {
	filter: string;
}

interface Props {
	filter?: (o: SelectOption<any>, f: string) => boolean;
	onClick: (o: SelectOption<any>) => void;
	options: SelectOption<any>[];
}

export const FormikSelectSinglePopup = (p: Props) => {
	const formik1 = useFormikContext();
	const formik2 = useFormik<State>({
		initialValues: {
			filter: "",
		},
		onSubmit: async (s: State) => {},
	});

	const f = formik2.getFieldMeta("filter").value.toLowerCase();

	return (
		<FormikProvider value={formik2}>
			<Root>
				{p.filter && <FormikInputText isFocus name={"filter"} />}
				{/*<Stripes size={1} />*/}
				<RootScroll>
					{p.options
						.filter((o) => f == "" || (p.filter?.(o, f) ?? true))
						.map((o, oIndex) => {
							return (
								<FormikSelectSingleItem
									//
									key={oIndex + o.value}
									onClick={p.onClick}
									option={o}
								/>
							);
						})}
				</RootScroll>
			</Root>
		</FormikProvider>
	);
};
