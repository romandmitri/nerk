import { AlertItem } from "@/src/common/components/alert/component/AlertItem";
import { getAlertDisplayList } from "@/src/common/components/alert/type/AlertDisplay";
import { AlertInstruction } from "@/src/common/components/alert/type/AlertInstruction";
import { getAlertStatusList } from "@/src/common/components/alert/type/AlertStatus";
import { generateGuid } from "@/src/common/utility/guid/GUID";
import { getRandomString } from "@/src/common/utility/random/String";
import React from "react";
import styled from "styled-components";

const Root = styled.section`
	& {
		text-align: center;
	}
`;

export const DevAlertList = () => {
	const items: AlertInstruction[] = [];
	for (const s of getAlertStatusList()) {
		for (const d of getAlertDisplayList()) {
			items.push({
				guid: generateGuid(),
				content: getRandomString(2, 30),
				display: d,
				status: s,
			});
		}
	}
	// return <AlertList items={items} onItemClose={() => {}} />;
	return (
		<Root>
			{items.map((item) => (
				<AlertItem key={item.guid} item={item} onItemClose={() => {}} />
			))}
		</Root>
	);
};
