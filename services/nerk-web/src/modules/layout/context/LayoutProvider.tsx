import { Config } from "@/src/common/config/Config";
import { consoleLog } from "@/src/common/utility/log/Log";
import { createContext, ReactNode, useEffect, useState } from "react";

export type DocumentTitleParts = Array<string | undefined>;

export interface LayoutContextInterface {
	Dimensions: Dimensions;
	DocumentTitleSet: (parts?: DocumentTitleParts) => void;
	IsTouch: boolean;
}

export const LayoutContext = createContext<LayoutContextInterface>({
	Dimensions: { width: window.innerWidth, height: window.innerHeight },
	DocumentTitleSet: () => null,
	IsTouch: false,
});

interface Dimensions {
	width: number;
	height: number;
}

interface Props {
	children: ReactNode;
}

export const LayoutProvider = (p: Props) => {
	// https://www.geeksforgeeks.org/how-to-detect-touch-screen-device-using-javascript/
	const isTouch = "ontouchstart" in window || navigator.maxTouchPoints > 0;

	const [dimensions, setDimensions] = useState<Dimensions>({
		width: window.innerWidth,
		height: window.innerHeight,
	});

	const handleResize = () => {
		consoleLog("LayoutProvider.handleResize");
		setDimensions({
			width: window.innerWidth,
			height: window.innerHeight,
		});
	};

	useEffect(() => {
		window.addEventListener("resize", handleResize);
		return () => {
			window.removeEventListener("resize", handleResize);
		};
	}, []);

	const context: LayoutContextInterface = {
		Dimensions: dimensions,
		DocumentTitleSet: (parts?: DocumentTitleParts) => {
			document.title = [Config.Title, ...(parts || [])]
				.map((part) => (part ?? "").trim())
				.filter((part) => part.length)
				.join(" | ");
		},
		IsTouch: isTouch,
	};

	return <LayoutContext.Provider value={context}>{p.children}</LayoutContext.Provider>;
};
