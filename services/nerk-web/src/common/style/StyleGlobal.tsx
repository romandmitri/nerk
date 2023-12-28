import { StyleColor } from "@/src/common/style/StyleColor";
import { createGlobalStyle, css } from "styled-components";

export const FontFamily = css`
	//font-family: "Roboto", sans-serif;
	font-family: "Roboto Condensed", sans-serif;
	//font-family: "Roboto Mono", sans-serif;
	//font-family: monospace;
`;

export const StyleGlobal = createGlobalStyle`

	body {
		background: transparent;
		color: ${StyleColor.Text};
		${FontFamily};
		//font-weight: normal;
		font-weight: lighter;
		font-size: 18px;
		//letter-spacing: -.03em;
		line-height: 1.4;
		margin: 0;
		//Firefox break anchors weird with this due to negative margins.
		//word-break: break-word;
	}

	button, button:focus, button:hover,
	input, input:focus, input,
	option, option:focus, option:hover,
	select, select:focus, select:hover,
	textarea, textarea:focus textarea:hover {
		box-sizing: border-box;
		color: inherit;
		${FontFamily};
		font-size: inherit;
		font-weight: inherit;
		line-height: inherit;
		margin: 0;
		outline: none;
		padding: 0;
	}

	input,
	select,
	textarea {
		display: block;
		width: 100%;
	}

	a,
	a:active,
	a:hover {
		color: inherit;
		text-decoration: none;
	}

	a:hover {
		text-decoration: underline;
	}

	b {
		font-weight: bold;
		font-weight: normal;
	}

	small {
		font-size: .8em;
	}

	h1, h2, h3, h4, h5, h6 {
		font-weight: lighter;
		//font-weight: normal;
		margin: 0;
		padding: 0;
	}

	h1 {
		font-size: 2.0em;
		//font-weight: lighter;
		//font-weight: normal;
	}

	h2 {
		font-size: 1.8em;
		font-weight: lighter;
		//font-weight: normal;
	}

	h3 {
		font-size: 1.6em;
		//font-weight: lighter;
		//font-weight: bold;
	}

	h4 {
		font-size: 1.4em;
	}

	h5 {
		font-size: 1.2em;
	}

	h6 {
		font-size: 1.1em;
	}

	& p {
			//color: ${StyleColor.Text};
		margin: 0;
		padding: 0;
	}

	& ul {
		list-style: disc outside;
		padding: 0;
		margin: 0;
	}

	& li {
		padding: 0;
		margin: 0;
	}

	& li::marker {
		margin: 0;
		padding: 0;
	}
`;