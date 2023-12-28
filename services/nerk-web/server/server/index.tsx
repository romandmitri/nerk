const fs = require("fs");
const cheerio = require("cheerio");
const express = require("express");

const app = express();
const port = process.env.PORT || 80;

const envMake = () => {
	const envs = {};

	Object.keys(process.env)
		.filter((key) => key.startsWith("NERK_WEB_"))
		.forEach((key) => {
			envs[key] = process.env[key];
		});

	const pathGit = "/src/git.env";
	if (fs.existsSync(pathGit)) {
		String(fs.readFileSync(pathGit))
			.split("\n")
			.forEach((line) => {
				const [key, value] = line.split("=");
				if (
					[
						//
						"NERK_WEB_GIT_COMMIT_SHORT",
					].includes(key)
				) {
					envs[key] = value;
				}
			});
	}

	// const pathPackage = "/src/package.json";
	// if (fs.existsSync(pathPackage)) {
	// 	const pkg = require("/src/package.json");
	// 	envs["NERK_WEB_APP_VERSION"] = pkg.version;
	// }
	envs["NERK_WEB_APP_VERSION"] = process.env.npm_package_version;

	return envs;
};

const envs = envMake();
const _envs = `<script>window['_envs'] = ${JSON.stringify(envs)};</script>`;

const index = async (req, res) => {
	res.header("Cache-Control", "public, no-cache");

	const html = fs.readFileSync("dist/index.html");
	const $ = cheerio.load(html);
	const head = $("head");

	head.append(_envs);

	return res.send($.html());
};

const youtubeVideoDemo = async (req, res) => {
	res.redirect(302, "https://www.youtube.com/watch?v=zj2lU_eSmQU");
};

app.use("/video-demo", youtubeVideoDemo);
app.use("/$", index);
app.use("/", express.static("dist"));
app.use("/", index);

app.listen(port);
