const { merge } = require("webpack-merge");
const common = require("./webpack");
const path = require("path");

module.exports = merge(common, {
	entry: ["./src/index.tsx"],
	mode: "production",
	optimization: {
		minimize: true,
	},
	output: {
		// https://webpack.js.org/configuration/output/#outputfilename
		filename: "main.[fullhash].js",
		path: path.resolve(__dirname, "dist"),
		publicPath: "/",
		clean: true,
	},
});
