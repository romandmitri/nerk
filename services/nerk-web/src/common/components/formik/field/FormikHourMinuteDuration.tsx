import { FormikInputNumber } from "@/src/common/components/formik/field/FormikInputNumber";
import { FormikField } from "@/src/common/components/formik/FormikField";
import { consoleLog } from "@/src/common/utility/log/Log";
import { getHourMinuteAsStruct, getHourMinuteFromStruct, HourMinute, HourMinuteStruct } from "@/src/common/utility/time/HourMinute";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { FormikProvider, useFormik, useFormikContext } from "formik";
import { ReactNode, useContext, useEffect } from "react";
import styled from "styled-components";
import { number, object } from "yup";

const RootContent = styled.div`
	& {
		align-items: start;
		display: flex;
		flex: 1;
		flex-direction: row;
		gap: 4px;
		max-width: 200px;
	}
`;

interface Props {
	label?: ReactNode;
	description?: ReactNode;
	isDisabled?: boolean;
	isFocus?: boolean;
	name: string;
}

export const FormikHourMinuteDuration = (p: Props) => {
	const tc = useContext(TranslationContext);
	const formik1 = useFormikContext();
	const meta1 = formik1.getFieldMeta<HourMinute>(p.name);

	const validationSchemaNumber = number()
		.required(() => tc.Translate("field_required"))
		// .integer(() => tc.TranslateLater("Must be an integer."))
		.min(0, () => tc.TranslateLater("Stay positive!"));

	const formik2 = useFormik<HourMinuteStruct>({
		// enableReinitialize: true,
		initialValues: getHourMinuteAsStruct(meta1.value),
		validationSchema: object({
			hours: validationSchemaNumber,
			minutes: validationSchemaNumber,
		}),
		onSubmit: async (s: HourMinuteStruct) => {
			formik1.handleSubmit();
		},
	});

	useEffect(() => {
		const v2 = getHourMinuteFromStruct(formik2.values);
		formik1.setFieldValue(p.name, v2).catch(consoleLog);
	}, [formik2.values]);

	return (
		<FormikProvider value={formik2}>
			<FormikField label={p.label} description={p.description} name={p.name}>
				<RootContent>
					<FormikInputNumber
						//
						isDisabled={p.isDisabled}
						isFocus={p.isFocus}
						name={"hours"}
						placeholder={"hours"}
					/>
					<FormikInputNumber
						//
						isDisabled={p.isDisabled}
						isFocus={p.isFocus}
						name={"minutes"}
						placeholder={"minutes"}
					/>
				</RootContent>
			</FormikField>
		</FormikProvider>
	);
};
