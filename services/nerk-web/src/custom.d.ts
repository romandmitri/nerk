declare module "*.svg" {
	// const content: any;
	// export default content;
	import { FunctionComponent, SVGProps } from "react";
	const ReactComponent: FunctionComponent<SVGProps<SVGSVGElement> & { title?: string }>;
	export default ReactComponent;
}

declare module "*.gif" {
	const value: any;
	export = value;
}

declare module "*.jpg" {
	const value: any;
	export = value;
}

declare module "*.png" {
	const value: any;
	export = value;
}
