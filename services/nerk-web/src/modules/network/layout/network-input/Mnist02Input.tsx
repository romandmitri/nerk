import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { ButtonNavigate } from "@/src/common/components/button/ButtonNavigate";
import { Symbol } from "@/src/common/components/symbol/Symbol";
import { Config } from "@/src/common/config/Config";
import { StyleColor } from "@/src/common/style/StyleColor";
import { getParamString } from "@/src/common/utility/param/Param";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { LayoutToolbar } from "@/src/modules/layout/components/LayoutToolbar";
import { useLazyNetworkClassifyQuery } from "@/src/modules/network/redux/ApiCoreNetwork";
import { NetworkClassifyRequest, NetworkClassifyResponse } from "@/src/modules/network/redux/contracts/NetworkClassify";
import { RunnerType } from "@/src/modules/network/type/RunnerType";
import { ApiResponse } from "@/src/modules/redux/api/type/ApiResponse";
import { createRef, useContext } from "react";
import { ReactSketchCanvas } from "react-sketch-canvas";
import { ReactSketchCanvasRef } from "react-sketch-canvas/src/ReactSketchCanvas";
import styled from "styled-components";

const Root = styled.div`
	& {
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
`;

const RootRow = styled.div`
	& {
		display: flex;
		flex-direction: row;
		gap: 8px;
	}
`;

const RootCanvasInput = styled.div`
	& {
		border: 1px solid ${StyleColor.Border};
		display: inline-block;
	}
`;

const RootCanvasOutput = styled.canvas`
	& {
		border: 1px solid ${StyleColor.Border};
	}
`;

const RootLabel = styled.div`
	& {
		//font-size: 2em;
	}
`;

interface Props {}

export const Mnist02Input = (p: Props) => {
	// https://www.npmjs.com/package/react-sketch-canvas

	const tc = useContext(TranslationContext);

	const [apiClassify, apiClassifyState] = useLazyNetworkClassifyQuery();

	const inputSize = 224;
	const inputStroke = inputSize / 12;
	const inputRef = createRef<ReactSketchCanvasRef>();

	const outputSize = 28;
	const outputRef = createRef<HTMLCanvasElement>();
	const outputLabel = apiClassifyState.data?.data.label;

	const image = new Image();
	image.onload = async () => {
		const outputCanvas = outputRef.current!;
		const outputCtx = outputCanvas.getContext("2d")!;
		outputCtx.drawImage(image, 0, 0, inputSize, inputSize, 0, 0, outputCanvas.width, outputCanvas.height);
		const outputData = outputCanvas.toDataURL("image/png");
		const response = (await apiClassify({
			runner: RunnerType.MnistV2,
			input: outputData,
		} as NetworkClassifyRequest).unwrap()) as ApiResponse<NetworkClassifyResponse>;
	};

	const handleClassify = async () => {
		// https://stackoverflow.com/questions/33291436/how-to-resize-or-change-resolution-of-base64-image-through-manipulating-the-base
		const inputData = await inputRef.current!.exportImage("png");
		image.src = inputData;
	};

	const handleChange = async () => {
		// TODO: reidenzon - Will need a debounce!
		// consoleLog("change");
	};

	const handleReset = async () => {
		inputRef.current!.resetCanvas();
		const outputCanvas = outputRef.current!;
		const outputCtx = outputCanvas.getContext("2d")!;
		outputCtx.clearRect(0, 0, outputCanvas.width, outputCanvas.height);
	};

	return (
		<Root>
			<h2>{RunnerType.MnistV2}</h2>
			<LayoutToolbar>
				<ButtonNavigate
					pathTo={getParamString(`${Config.UrlBase}/api/network-diagram`, {
						runner: RunnerType.MnistV2,
					})}
					isNewTab
				>
					<Symbol icon={"stacks"} />
					<span>{"Diagram"}</span>
				</ButtonNavigate>
			</LayoutToolbar>
			<RootRow>
				<RootCanvasInput
					style={{
						width: `${inputSize}px`,
						height: `${inputSize}px`,
					}}
				>
					<ReactSketchCanvas
						//
						width={`${inputSize}px`}
						height={`${inputSize}px`}
						onChange={handleChange}
						ref={inputRef}
						strokeWidth={inputStroke}
						strokeColor={"#000"}
						style={{
							border: "none",
							borderRadius: 0,
						}}
					/>
				</RootCanvasInput>
				<RootCanvasOutput
					width={outputSize}
					height={outputSize}
					ref={outputRef}
					style={{
						width: `${outputSize}px`,
						height: `${outputSize}px`,
					}}
				/>
				<RootLabel>
					{tc.Translate("Label: {label}", {
						label: <b>{outputLabel}</b>,
					})}
				</RootLabel>
			</RootRow>
			<LayoutToolbar>
				<ButtonIcon onClick={handleReset}>
					<Symbol icon={"reset_image"} />
					<span>{"Reset"}</span>
				</ButtonIcon>
				<ButtonIcon onClick={handleClassify}>
					<Symbol icon={"network_node"} />
					<span>{"Classify"}</span>
				</ButtonIcon>
			</LayoutToolbar>
		</Root>
	);
};
