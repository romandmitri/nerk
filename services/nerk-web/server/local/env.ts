export {};

// TODO: reidenzon - This is intentionally NOT possible :(
// https://www.npmjs.com/package/dotenv-webpack

// TODO: reidenzon - Figure out how to loop these bad boys!
// const env = process.env;
// const envs = {};
// window["_envs"] = envs;
// Object.keys(env).forEach((key) => {
//  if (key.startsWith("NERK_WEB")) {
// 		envs[key] = env[key];
//  }
// });

window["_envs"] = {
	// https://docs.npmjs.com/cli/v9/using-npm/scripts#packagejson-vars
	NERK_WEB_APP_VERSION: process.env.npm_package_version,
	NERK_WEB_DEBUG_IS_LOG: process.env.NERK_WEB_DEBUG_IS_LOG,
	NERK_WEB_GIT_COMMIT_SHORT: process.env.NERK_WEB_GIT_COMMIT_SHORT,
	NERK_WEB_URL_BASE: process.env.NERK_WEB_URL_BASE, // ie: http://localhost:401, https://nerk.ca
	NERK_WEB_URL_PATH: process.env.NERK_WEB_URL_PATH, // ie: /, /web
};
