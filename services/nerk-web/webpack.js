const path = require("path");
const HtmlWebpackPlugin = require("html-webpack-plugin");

module.exports = {
	module: {
		rules: [
			{
				test: /\.(ico|ttf|woff|woff2)$/,
				use: "url-loader",
				exclude: [/node_modules/],
			},
			{
				test: /\.svg$/,
				use: [
					{
						loader: "@svgr/webpack",
						options: {
							typescript: true,
							ext: "tsx",
						},
					},
				],
			},
			// {
			// 	test: /\.txt$/i,
			// 	use: "raw-loader",
			// 	exclude: [/node_modules/],
			// },
			{
				test: /\.(gif|jpg|png)$/,
				type: "asset/resource",
			},
			{
				test: /\.(ts|tsx)$/,
				loader: "ts-loader",
				exclude: [/node_modules/],
			},
		],
	},
	plugins: [
		new HtmlWebpackPlugin({
			favicon: "public/favicon.png",
			filename: path.resolve(__dirname, "dist/index.html"),
			inject: "head",
			template: "src/index.html",
		}),
	],
	resolve: {
		alias: {
			"@/src": path.resolve(__dirname, "src"),
		},
		extensions: [".js", ".jsx", ".ts", ".tsx"],
	},
};
