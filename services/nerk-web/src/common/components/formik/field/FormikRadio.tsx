import { FieldStyle } from "@/src/common/components/field/FieldStyle";
import { FormikField } from "@/src/common/components/formik/FormikField";
import { StyleColor } from "@/src/common/style/StyleColor";
import { SelectOption } from "@/src/common/utility/option/SelectOption";
import { useFormikContext } from "formik";
import { ReactNode } from "react";
import styled from "styled-components";

const RootContent = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex: 1;
		flex-direction: column;
		//gap: 4px;
	}
`;

const RootLabel = styled.label`
	& {
		align-items: center;
		cursor: pointer;
		display: flex;
		flex-direction: row;
		gap: 4px;
	}

	& {
		${FieldStyle.Rest};
		border-bottom: none;
		color: ${StyleColor.FieldDescription};
		font-size: 0.8em;
	}

	&:focus,
	&:hover {
		${FieldStyle.Active};
		border-bottom: none;
	}
`;

const RootInput = styled.input`
	& {
		width: 18px;
	}
`;

const RootSpan = styled.span`
	& {
		flex: 1;
	}
`;

interface Props {
	description?: ReactNode;
	label?: ReactNode;
	isDisabled?: boolean;
	name: string;
	options: SelectOption<any>[];
}

/** @deprecated TODO: reidenzon - Add support for option.caption as [ReactNode] type. */
export const FormikRadio = (p: Props) => {
	const formik = useFormikContext();
	const meta = formik.getFieldMeta(p.name);
	return (
		<FormikField label={p.label} description={p.description} name={p.name}>
			<RootContent>
				{p.options.map((o) => {
					// TODO: reidenzon - Do NOT use <select><option> tag, use <div> instead.
					return (
						<RootLabel key={o.value}>
							<RootInput
								//
								checked={o.value == meta.value}
								disabled={p.isDisabled}
								name={p.name}
								onBlur={formik.handleBlur}
								onChange={formik.handleChange}
								type={"radio"}
								value={o.value}
							/>
							<RootSpan>{o.caption}</RootSpan>
						</RootLabel>
					);
				})}
			</RootContent>
		</FormikField>
	);
};
