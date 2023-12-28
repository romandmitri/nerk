const { merge } = require("webpack-merge");
const common = require("./webpack");
const Dotenv = require("dotenv-webpack");
const ForkTsCheckerWebpackPlugin = require("fork-ts-checker-webpack-plugin");
const path = require("path");

module.exports = merge(common, {
	// https://webpack.js.org/configuration/dev-server
	devServer: {
		allowedHosts: "all",
		client: {
			logging: "verbose",
			overlay: true,
			progress: true,
			webSocketURL: "ws://0.0.0.0:400/ws",
			// webSocketURL: "ws://0.0.0.0:400/web/ws",
		},
		compress: true,
		historyApiFallback: {
			index: "/",
			// index: "/web/",
		},
		host: "0.0.0.0",
		hot: true,
		port: 80,
	},
	// devtool: "cheap-source-map", // ts-loader
	devtool: "inline-source-map", // ts-loader-fork
	entry: ["./server/local/env.ts", "./src/index.tsx"],
	mode: "development",
	optimization: {
		minimize: false,
	},
	output: {
		// https://webpack.js.org/configuration/output/#outputfilename
		filename: "main.[fullhash].js",
		path: path.resolve(__dirname, "dist"),
		publicPath: "/",
		// publicPath: "/web/",
		clean: true,
	},
	plugins: [
		new Dotenv({ systemvars: true }),
		new Dotenv({ path: "./git.env" }),
		new ForkTsCheckerWebpackPlugin(), // ts-loader
	],
});
