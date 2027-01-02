import { cloudflare } from "@cloudflare/vite-plugin";
import { defineConfig } from "vite";
import { go } from "../../vite-plugin-go.ts";

export default defineConfig({
	server: { port: 8787, strictPort: true },
	plugins: [
		go("app"),
		// ローカルの D1 を app と admin で共有する
		cloudflare({ inspectorPort: 9229, persistState: { path: `../../.cloudflare/${process.env.D1_STATE ?? "state"}` } }),
	],
});
