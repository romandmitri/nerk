import { GridRow } from "@/src/common/components/grid/GridRow";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { ApiResponseMessage } from "@/src/modules/redux/api/type/ApiResponseMessage";
import styled from "styled-components";

const Root = styled.div`
	& {
		display: flex;
		flex-direction: column;
		gap: ${StyleCommon.ModalPadding / 2}px;
	}
`;

interface Props {
	request: Request;
	response: Response;
	messages?: ApiResponseMessage[];
}

export const ApiUrlErrorContent = (p: Props) => {
	const request = p.request;
	const response = p.response;
	const messages = p.messages;
	return (
		<Root>
			<div>
				<GridRow>{`${response.status} ${response.statusText}`}</GridRow>
				<GridRow>
					<span>{`${request.method} ${request.url}`}</span>
				</GridRow>
			</div>
			{messages?.map((m, mIndex) => {
				return (
					<GridRow key={mIndex}>
						{/*<Symbol icon={"problem"} />*/}
						<span>{m.content}</span>
					</GridRow>
				);
			})}
		</Root>
	);
};
