import { AlertInstruction } from "@/src/common/components/alert/type/AlertInstruction";
import { AlertStatusInfo, getAlertStatusInfo } from "@/src/common/components/alert/type/AlertStatus";
import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { GridRow } from "@/src/common/components/grid/GridRow";
import { Spacer } from "@/src/common/components/layout/Spacer";
import { Symbol } from "@/src/common/components/symbol/Symbol";
import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { GUID } from "@/src/common/utility/guid/GUID";
import { getTimeSizeHuman } from "@/src/common/utility/time/TimeSize";
import { LayoutToolbarWithHover } from "@/src/modules/layout/components/LayoutToolbar";
import { useEffect, useRef, useState } from "react";
import styled, { keyframes } from "styled-components";

const RootAnimation = keyframes`
	from {
		opacity: 0;
		//top: -50%;
	}
	to {
		opacity: 1;
		//top: 0;
	}
`;

const Root = styled.div<{
	$statusInfo: AlertStatusInfo;
}>`
	& {
		align-items: start;
		animation: ${RootAnimation} 200ms ease-out both;
		background: ${StyleColor.Background};
		// border: 1px solid ${StyleColor.Border};
		${StyleCommon.BoxShadow};
		border-radius: 4px;
		color: ${StyleColor.Text};
		display: flex;
		flex-direction: row;
		font-size: 0.8em;
		font-weight: normal;
		gap: 4px;
		max-width: 480px;
		min-width: 240px;
		padding: ${StyleCommon.ModalPadding / 2}px;
		pointer-events: initial;
		position: relative;
	}

	& b {
		font-weight: bolder;
	}

	${(p) => p.$statusInfo.Css};
`;

const RootColumn = styled.div`
	& {
		flex: 1;
	}
`;

const RootStatus = styled.div`
	& {
		font-weight: bolder;
		//text-transform: uppercase;
	}
`;

const RootContent = styled.div`
	& {
		padding-right: ${StyleCommon.ModalPadding}px;
	}
`;

const RootToolbar = LayoutToolbarWithHover(Root);

interface Props {
	item: AlertInstruction;
	onItemClose: (id: GUID) => void;
}

export const AlertItem = (p: Props) => {
	const a = p.item;
	const guid = a.guid!;
	// const displayInfo = getAlertDisplayInfo(a.display ?? AlertDisplay.Default);
	const statusInfo = getAlertStatusInfo(a.status);

	const generateTimeEnd = () => Date.now() + statusInfo.Timeout;
	const generateTimeRemaining = (timeEnd: EpochTimeStamp) => timeEnd - Date.now();

	const [isTimer, setIsTimer] = useState<boolean>(true);
	const [timeEnd, setTimeEnd] = useState<EpochTimeStamp>(generateTimeEnd);
	const [timeRemaining, setTimeRemaining] = useState(generateTimeRemaining(timeEnd));
	const timeSize = getTimeSizeHuman(timeRemaining);

	const refTimer = useRef<number>();

	const handleStart = () => {
		const timeEndNew = generateTimeEnd();
		setTimeEnd(timeEndNew);
		refTimer.current = window.setInterval(() => {
			setTimeRemaining(generateTimeRemaining(timeEndNew));
		}, 400);
	};

	const handleStop = () => {
		clearInterval(refTimer.current);
		const timeEndNew = generateTimeEnd();
		setTimeEnd(timeEndNew);
		setTimeRemaining(generateTimeRemaining(timeEndNew));
	};

	const handleClose = () => {
		p.onItemClose(guid);
	};

	useEffect(() => {
		isTimer && handleStart();
		return () => handleStop();
	}, [isTimer]);

	useEffect(() => {
		if (timeRemaining < 0) {
			handleClose();
		}
	}, [timeRemaining]);

	return (
		<Root
			//
			$statusInfo={statusInfo}
			onMouseEnter={() => setIsTimer(false)}
			onMouseLeave={() => setIsTimer(true)}
		>
			<Symbol icon={statusInfo.Icon} />
			<RootColumn>
				<GridRow>
					<RootStatus>{statusInfo.Name}</RootStatus>
					<Spacer />
					<ButtonIcon onClick={handleClose}>
						{isTimer && <span>{timeSize}</span>}
						<Symbol icon={"close"} />
					</ButtonIcon>
				</GridRow>
				<RootContent className={"AlertItem-RootContent"}>{a.content}</RootContent>
			</RootColumn>
		</Root>
	);
};